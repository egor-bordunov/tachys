// go f(x) und Channels. Sicher, weil Aufgaben nur Kopien und Channels bekommen.
package compiler

import (
	"fmt"
	"strings"
)

func isChan(t string) bool { return strings.HasPrefix(t, "chan:") }

func elemOf(t string) string { return strings.TrimSuffix(strings.TrimPrefix(t, "chan:"), ";") }

// copyable: darf zwischen Aufgaben wandern, ohne Speicher zu teilen.
func (g *gen) copyable(t string) bool {
	if isInt(t) || isFloat(t) || t == "bool" || t == "char" || t == "string" || g.enums[t] {
		return true
	}
	if _, _, ok := fixed(t); ok {
		return g.copyable(t[:strings.LastIndexByte(t, '[')])
	}
	s := g.structs[t]
	if s == nil {
		return false
	}
	for _, f := range s.Fields {
		if !g.copyable(f.Type) {
			return false
		}
	}
	return true
}

func isSlice(t string) bool { return strings.HasSuffix(t, "[]") }

// sendable: durch Channels gehen Werte und Kopien ganzer Arrays und maps.
func (g *gen) sendable(t string) bool {
	if isMap(t) {
		k, v := mapTypes(t)
		return g.copyable(k) && g.copyable(v)
	}
	if isSlice(t) {
		return g.copyable(strings.TrimSuffix(t, "[]"))
	}
	return g.copyable(t)
}

// slotType: so sieht ein Wert in einem Channel aus.
func slotType(t string) string {
	if isSlice(t) {
		return "{ ptr, i32 }"
	}
	return llType[t]
}

func (g *gen) registerChan(t string, line int) {
	elem := elemOf(t)
	g.register(elem, line)
	if !g.sendable(elem) {
		fail(line, "durch einen Channel gehen nur Werte ohne Zeiger, nicht %s", elem)
	}
	llType[t] = "ptr"
}

func (g *gen) makeChan(e *Expr) (string, string) {
	g.register(e.Text, e.Line)
	t, n := "int", "0" // ohne Größe: ungepuffert
	if len(e.Args) > 0 {
		t, n = g.value(e.Args[0])
	}
	if t != "int" {
		fail(e.Line, "die Größe eines Channels ist ein int")
	}
	return e.Text, g.op("call ptr @chan_new(i64 %s, i32 %s)", sizeOf(slotType(elemOf(e.Text))), n)
}

func (g *gen) channel(e *Expr) (string, string) {
	t, v := g.value(e)
	if !isChan(t) {
		fail(e.Line, "hier wird ein Channel erwartet, nicht %s", t)
	}
	return t, v
}

// payload legt den zu sendenden Wert (bei Arrays und maps eine Kopie) ab.
func (g *gen) payload(e *Expr, elem string, line int) string {
	var v string
	switch {
	case isMap(elem):
		m := g.mapArg(e)
		if m.typ != elem {
			fail(line, "der Channel nimmt %s, nicht %s", elem, m.typ)
		}
		v = g.op("call ptr @map_clone(ptr %s)", m.ptr)
	case isSlice(elem):
		a := g.array(e.Text, line)
		if e.Kind != "IDENT" || a.typ != elem {
			fail(line, "der Channel nimmt eine Variable vom Typ %s", elem)
		}
		kind := llType[strings.TrimSuffix(elem, "[]")]
		atomic := 0
		if allocator(kind) == "tachys_calloc_atomic" {
			atomic = 1
		}
		bytes := g.op("mul i64 %s, %s", g.op("sext i32 %s to i64", a.size), sizeOf(kind))
		data := g.op("call ptr @tachys_clone(ptr %s, i64 %s, i32 %d)", a.ptr, bytes, atomic)
		first := g.op("insertvalue { ptr, i32 } undef, ptr %s, 0", data)
		v = g.op("insertvalue { ptr, i32 } %s, i32 %s, 1", first, a.size)
	default:
		t, x := g.typed(e, elem)
		if t != elem {
			fail(line, "der Channel nimmt %s, nicht %s", elem, t)
		}
		v = x
	}
	p := g.name("%v")
	fmt.Fprintf(&g.allocas, "  %s = alloca %s\n", p, slotType(elem))
	g.emit("store %s %s, ptr %s", slotType(elem), v, p)
	return p
}

// inbox: Platz für einen empfangenen Wert, vorbelegt für geschlossene Channels.
func (g *gen) inbox(elem string) string {
	p := g.name("%v")
	fmt.Fprintf(&g.allocas, "  %s = alloca %s\n", p, slotType(elem))
	switch {
	case isMap(elem):
		g.emit("store ptr null, ptr %s", p)
	case isSlice(elem):
		g.emit("store { ptr, i32 } zeroinitializer, ptr %s", p)
	default:
		g.emit("store %s %s, ptr %s", llType[elem], g.zero(elem), p)
	}
	return p
}

// take liest den Wert aus der inbox. Eine fehlende map wird zur leeren map.
func (g *gen) take(elem, p string) string {
	v := g.op("load %s, ptr %s", slotType(elem), p)
	if !isMap(elem) {
		return v
	}
	k, val := mapTypes(elem)
	text := 0
	if k == "string" {
		text = 1
	}
	empty, done := g.name("empty"), g.name("got")
	g.emit("br i1 %s, label %%%s, label %%%s", g.op("icmp eq ptr %s, null", v), empty, done)
	g.label(empty)
	g.emit("store ptr %s, ptr %s", g.op("call ptr @map_new(i64 %s, i64 %s, i32 %d)", sizeOf(llType[k]), sizeOf(llType[val]), text), p)
	g.emit("br label %%%s", done)
	g.label(done)
	return g.op("load ptr, ptr %s", p)
}

// bind legt eine Variable für einen schon berechneten Wert an.
func (g *gen) bind(name, t, v string) {
	scope := g.scopes[len(g.scopes)-1]
	switch {
	case isSlice(t):
		ptr := g.op("extractvalue { ptr, i32 } %s, 0", v)
		size := g.op("extractvalue { ptr, i32 } %s, 1", v)
		scope[name] = variable{typ: t, ptr: ptr, size: size}
	case isRef(t):
		scope[name] = variable{typ: t, ptr: v}
	default:
		p := g.home(name, t)
		g.emit("store %s %s, ptr %s", llType[t], v, p)
		scope[name] = variable{typ: t, ptr: p}
	}
}

func (g *gen) send(s *Stmt) {
	t, c := g.channel(s.Args[0])
	g.emit("call void @chan_send(ptr %s, ptr %s)", c, g.payload(s.Value, elemOf(t), s.Line))
}

// recv liefert Typ, Wert und ob der Channel noch offen war.
func (g *gen) recv(e *Expr) (string, string, string) {
	t, c := g.channel(e.Args[0])
	elem := elemOf(t)
	p := g.inbox(elem)
	ok := g.op("call i32 @chan_recv(ptr %s, ptr %s)", c, p)
	return elem, g.take(elem, p), g.op("icmp ne i32 %s, 0", ok)
}

func (g *gen) receive(e *Expr) (string, string) {
	t, v, _ := g.recv(e)
	return t, v
}

// for (v := range c): bis der Channel geschlossen und leer ist.
func (g *gen) chanLoop(s *Stmt, c variable) {
	if s.RangeIndex {
		fail(s.Line, "range über einen Channel hat keinen Index")
	}
	elem := elemOf(c.typ)
	handle := g.op("load ptr, ptr %s", c.ptr) // der Channel zu Beginn der Schleife
	head, body, done := g.name("head"), g.name("body"), g.name("done")
	g.emit("br label %%%s", head)
	g.label(head)
	p := g.inbox(elem)
	ok := g.op("call i32 @chan_recv(ptr %s, ptr %s)", handle, p)
	g.emit("br i1 %s, label %%%s, label %%%s", g.op("icmp ne i32 %s, 0", ok), body, done)
	g.label(body)
	g.scopes = append(g.scopes, map[string]variable{})
	if s.RangeValue != "_" {
		g.bind(s.RangeValue, elem, g.take(elem, p))
	}
	g.loops = append(g.loops, loop{brk: done, cont: head, depth: len(g.owned), cdepth: len(g.owned)})
	g.block(s.Else)
	g.loops = g.loops[:len(g.loops)-1]
	g.scopes = g.scopes[:len(g.scopes)-1]
	g.emit("br label %%%s", head)
	g.label(done)
}

func (g *gen) selectStmt(s *Stmt) {
	const kind = "{ ptr, ptr, i32 }"
	var ops []*Case
	var def *Case
	for _, c := range s.Cases {
		if c.Values == nil {
			def = c
		} else {
			ops = append(ops, c)
		}
	}
	list := g.name("%sel")
	fmt.Fprintf(&g.allocas, "  %s = alloca [%d x %s]\n", list, max(len(ops), 1), kind)
	elems, boxes := make([]string, len(ops)), make([]string, len(ops))
	for i, c := range ops {
		t, ch := g.channel(c.Values[0])
		elems[i] = elemOf(t)
		send := 0
		if len(c.Values) > 1 {
			send, boxes[i] = 1, g.payload(c.Values[1], elems[i], c.Line)
		} else {
			boxes[i] = g.inbox(elems[i])
		}
		at := g.op("getelementptr %s, ptr %s, i32 %d", kind, list, i)
		for k, value := range []string{"ptr " + ch, "ptr " + boxes[i], fmt.Sprintf("i32 %d", send)} {
			g.emit("store %s, ptr %s", value, g.op("getelementptr %s, ptr %s, i32 0, i32 %d", kind, at, k))
		}
	}
	hasDefault := 0
	if def != nil {
		hasDefault = 1
	}
	okPtr := g.alloca("int")
	chosen := g.op("call i32 @chan_select(ptr %s, i32 %d, i32 %d, ptr %s)", list, len(ops), hasDefault, okPtr)
	done := g.name("done")
	outer := loop{}
	if len(g.loops) > 0 {
		outer = g.loops[len(g.loops)-1]
	}
	run := func(c *Case) {
		g.loops = append(g.loops, loop{brk: done, cont: outer.cont, depth: len(g.owned), cdepth: outer.cdepth})
		g.block(c.Body)
		g.loops = g.loops[:len(g.loops)-1]
		g.emit("br label %%%s", done)
	}
	for i, c := range ops {
		body, next := g.name("case"), g.name("next")
		g.emit("br i1 %s, label %%%s, label %%%s", g.op("icmp eq i32 %s, %d", chosen, i), body, next)
		g.label(body)
		g.scopes = append(g.scopes, map[string]variable{})
		if c.Value != "" {
			g.bind(c.Value, elems[i], g.take(elems[i], boxes[i]))
		}
		if c.Ok != "" {
			g.bind(c.Ok, "bool", g.op("icmp ne i32 %s, 0", g.op("load i32, ptr %s", okPtr)))
		}
		run(c)
		g.scopes = g.scopes[:len(g.scopes)-1]
		g.label(next)
	}
	if def != nil {
		run(def)
	} else {
		g.emit("br label %%%s", done)
	}
	g.label(done)
}

// selectStmt liest select { case v := <-c: ... case c <- x: ... default: ... }
func (p *parser) selectStmt(s *Stmt) {
	s.Kind = "SELECT"
	p.expect("{")
	def := false
	for p.skipEnds(); p.peek().Text != "}"; p.skipEnds() {
		t := p.next()
		c := &Case{Line: t.Line}
		var first []*Stmt // Zuweisungen an die Variablen des Falls
		switch {
		case t.Text == "default" && !def:
			def = true
		case t.Text == "case":
			var targets []*Expr
			declare := false
			var x *Expr
			if p.peek().Text != "<-" {
				x = p.expr(8)
				if p.peek().Text == "<-" { // senden
					p.next()
					c.Values = []*Expr{x, p.expr(1)}
					break
				}
				targets = append(targets, x)
				if p.peek().Text == "," {
					p.next()
					targets = append(targets, p.expr(8))
				}
				if p.peek().Text == ":" {
					p.next()
					declare = true
				}
				p.expect("=")
			}
			r := p.expr(1)
			if r.Kind != "RECV" {
				fail(t.Line, "nach case steht <-c, v := <-c oder c <- wert")
			}
			c.Values = r.Args
			for i, target := range targets {
				if target.Kind == "IDENT" && target.Text == "_" {
					continue
				}
				tmp := p.hidden()
				if i == 0 {
					c.Value = tmp
				} else {
					c.Ok = tmp
				}
				a := &Stmt{Kind: "ASSIGN", Op: "=", Value: &Expr{Kind: "IDENT", Text: tmp, Line: t.Line}, Line: t.Line}
				if declare {
					if target.Kind != "IDENT" {
						fail(t.Line, "vor := steht ein Name")
					}
					a.Kind, a.Name = "DECL", target.Text
				} else {
					lvalue(a, target)
				}
				first = append(first, a)
			}
		default:
			fail(t.Line, "case oder default erwartet, %q gefunden", t.Text)
		}
		p.expect(":")
		c.Body = first
		for p.skipEnds(); p.peek().Text != "case" && p.peek().Text != "default" && p.peek().Text != "}"; p.skipEnds() {
			c.Body = append(c.Body, p.stmt())
		}
		s.Cases = append(s.Cases, c)
	}
	p.expect("}")
}

// spawn: go f(a, b). Die Werte werden jetzt berechnet und kopiert.
func (g *gen) spawn(s *Stmt) {
	e := s.Value
	f := g.funcs[e.Text]
	switch {
	case f == nil || g.declared(e.Text) || e.Text == "main":
		fail(s.Line, "nach go steht der Aufruf einer eigenen Funktion")
	case f.Ret != "void":
		fail(s.Line, "%s liefert einen Wert, den bei go niemand bekommt: nimm einen Channel", e.Text)
	case len(e.Args) != len(f.Params):
		fail(s.Line, "%s braucht %d Werte", e.Text, len(f.Params))
	case g.changesGlobals[e.Text]:
		fail(s.Line, "%s ändert globale Variablen und darf nicht mit go laufen", e.Text)
	case g.racy[e.Text] != "":
		fail(s.Line, "%s liest %s, das sich ändern kann (Datenrennen): übergib den Wert oder nimm const", e.Text, g.racy[e.Text])
	}
	var types, values []string
	for i, a := range e.Args {
		p := f.Params[i]
		if !isChan(p.Type) && !g.copyable(p.Type) {
			fail(s.Line, "%s: %s wäre geteilter Speicher (Datenrennen), bei go gehen nur Kopien und Channels", p.Name, p.Type)
		}
		t, v := g.typed(a, p.Type)
		if t != p.Type {
			fail(s.Line, "%s erwartet %s, nicht %s", p.Name, p.Type, t)
		}
		types, values = append(types, llType[t]), append(values, v)
	}
	pack := "{ " + strings.Join(types, ", ") + " }"
	if len(types) == 0 {
		pack = "{ i8 }"
	}
	ctx := g.op("call ptr @tachys_calloc(i64 1, i64 %s)", sizeOf(pack))
	wrapper := g.name("@go")
	var body strings.Builder
	var args []string
	for i := range types {
		g.emit("store %s %s, ptr %s", types[i], values[i], g.op("getelementptr %s, ptr %s, i32 0, i32 %d", pack, ctx, i))
		fmt.Fprintf(&body, "  %%p%d = getelementptr %s, ptr %%ctx, i32 0, i32 %d\n  %%a%d = load %s, ptr %%p%d\n", i, pack, i, i, types[i], i)
		args = append(args, fmt.Sprintf("%s %%a%d", types[i], i))
	}
	fmt.Fprintf(&g.extra, "define internal void %s(ptr %%ctx) #0 {\n%s  call void @tc_%s(%s)\n  ret void\n}\n\n", wrapper, body.String(), f.Name, strings.Join(args, ", "))
	g.emit("call void @tachys_go(ptr %s, ptr %s)", wrapper, ctx)
}

// channelUsers findet Funktionen, die (auch über andere) Channels, go oder
// sync.Wait benutzen. In par for sind sie verboten: dessen Threads kennt die
// Deadlock-Erkennung nicht.
func channelUsers(funcs []*Func) map[string]bool {
	out := map[string]bool{}
	for changed := true; changed; {
		changed = false
		for _, f := range funcs {
			uses := false
			for _, p := range f.Params {
				uses = uses || isChan(p.Type)
			}
			walk(f.Body, func(s *Stmt) {
				switch s.Kind {
				case "GO", "SEND", "SELECT", "RECV2":
					uses = true
				case "DECL":
					uses = uses || isChan(s.Type)
				}
			}, func(e *Expr) {
				switch {
				case e.Kind == "RECV" || e.Kind == "MAKECHAN":
					uses = true
				case e.Kind == "CALL" && (e.Text == "sync.Wait" || e.Text == "close"):
					uses = true
				case (e.Kind == "CALL" || e.Kind == "IDENT") && out[e.Text]:
					uses = true
				}
			})
			if uses && !out[f.Name] {
				out[f.Name], changed = true, true
			}
		}
	}
	return out
}

// calls meldet jede Funktion, die e aufrufen (oder als Wert weitergeben) könnte.
func calls(e *Expr, funcs []*Func, use func(name string)) {
	switch e.Kind {
	case "CALL", "IDENT":
		use(e.Text)
	case "METHOD": // der Typ steht hier noch nicht fest: alle Methoden dieses Namens
		for _, f := range funcs {
			if strings.HasSuffix(f.Name, "."+e.Text) {
				use(f.Name)
			}
		}
	}
}

// racyReads liefert je Funktion eine globale Variable, die sie (auch über andere
// Funktionen) liest und die irgendwo im Programm geändert wird. Solche Funktionen
// dürfen nicht mit go laufen, sonst läse eine Aufgabe, während jemand schreibt.
func (g *gen) racyReads(funcs []*Func) map[string]string {
	// Parameter verdecken eine globale Variable in der ganzen Funktion. Lokale
	// Variablen zählen absichtlich nicht: davor könnte die globale gemeint sein.
	shadowed := func(f *Func, name string) bool {
		for _, p := range f.Params {
			if p.Name == name {
				return true
			}
		}
		return false
	}
	changed := map[string]bool{}
	for _, f := range funcs {
		mark := func(name string) {
			if v, ok := g.global[name]; ok && !v.constant && !shadowed(f, name) {
				changed[name] = true
			}
		}
		walk(f.Body, func(s *Stmt) {
			if s.Kind == "ASSIGN" {
				mark(s.Name)
			}
		}, func(e *Expr) {
			if e.Kind == "UNARY" && e.Text == "&" { // über den Zeiger änderbar
				mark(root(e.Args[0]))
			}
		})
	}
	out := map[string]string{}
	for again := true; again; {
		again = false
		for _, f := range funcs {
			if out[f.Name] != "" {
				continue
			}
			found := ""
			walk(f.Body, func(*Stmt) {}, func(e *Expr) {
				if (e.Kind == "IDENT" || e.Kind == "INDEX") && changed[e.Text] && !shadowed(f, e.Text) {
					found = e.Text
				}
				calls(e, funcs, func(name string) {
					if out[name] != "" {
						found = out[name]
					}
				})
			})
			if found != "" {
				out[f.Name], again = found, true
			}
		}
	}
	return out
}
