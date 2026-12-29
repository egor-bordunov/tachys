// par for: die Schleife wird zu einer eigenen Funktion, die auf allen Kernen läuft.
package compiler

import (
	"fmt"
	"strings"
)

// walk besucht jeden Ausdruck und jede Anweisung.
func walk(list []*Stmt, stmt func(*Stmt), expr func(*Expr)) {
	var e func(*Expr)
	e = func(x *Expr) {
		if x == nil {
			return
		}
		expr(x)
		for _, a := range x.Args {
			e(a)
		}
	}
	for _, s := range list {
		if s == nil {
			continue
		}
		stmt(s)
		e(s.Value)
		e(s.Index)
		e(s.Size)
		for _, a := range s.Args {
			e(a)
		}
		for _, step := range s.Path {
			e(step.Index)
		}
		walk([]*Stmt{s.Init, s.Post}, stmt, expr)
		walk(s.Body, stmt, expr)
		walk(s.Else, stmt, expr)
		for _, c := range s.Cases {
			for _, v := range c.Values {
				e(v)
			}
			walk(c.Body, stmt, expr)
		}
	}
}

// parCheck erlaubt nur Schleifen ohne Datenrennen und liefert die benutzten Variablen.
func (g *gen) parCheck(s *Stmt) (string, []string) {
	in, c, post := s.Init, s.Value, s.Post
	if in == nil || in.Kind != "DECL" || in.Type != "int" || in.Value == nil ||
		c == nil || c.Text != "<" || len(c.Args) != 2 || c.Args[0].Text != in.Name ||
		post == nil || post.Op != "++" || post.Name != in.Name || post.Index != nil {
		fail(s.Line, "par for braucht die Form: par for (int i = a; i < b; i++)")
	}
	i := in.Name
	outer := func(name string) (variable, bool) {
		for k := len(g.scopes) - 1; k >= 0; k-- {
			if v, ok := g.scopes[k][name]; ok {
				return v, true
			}
		}
		return variable{}, false
	}
	var used []string
	seen, written := map[string]bool{}, map[string]bool{}
	use := func(name string) {
		if _, ok := outer(name); ok && !seen[name] && name != s.Reduce {
			seen[name] = true
			used = append(used, name)
		}
	}
	walk(s.Body, func(t *Stmt) {
		switch t.Kind {
		case "GO", "SEND", "SELECT", "RECV2":
			fail(t.Line, "go und Channels gehen nicht in par for")
		case "RETURN":
			fail(t.Line, "return geht nicht in par for")
		case "DECL":
			if g.hasPointer(t.Type) {
				fail(t.Line, "Zeiger gehen in par for nicht")
			}
			_, global := g.global[t.Name]
			if _, ok := outer(t.Name); ok && !global || t.Name == i {
				fail(t.Line, "%s gibt es schon außerhalb der Schleife", t.Name)
			}
		case "ASSIGN":
			if s.Reduce != "" && t.Name == s.Reduce {
				if t.Op != "+=" && t.Op != "++" || t.Index != nil || t.Path != nil || t.Deref {
					fail(t.Line, "%s darf in par for nur mit += oder ++ wachsen", t.Name)
				}
				return
			}
			use(t.Name)
			if t.Name == i {
				fail(t.Line, "%s darf in par for nicht verändert werden", i)
			}
			if v, ok := outer(t.Name); ok {
				if v.size == "" || t.Index == nil || t.Index.Kind != "IDENT" || t.Index.Text != i {
					fail(t.Line, "in par for darfst du außen nur %s[%s] ändern", t.Name, i)
				}
				written[t.Name] = true
			}
		}
	}, func(e *Expr) {
		if s.Reduce != "" && e.Text == s.Reduce && (e.Kind == "IDENT" || e.Kind == "INDEX") {
			fail(e.Line, "%s ist in der Schleife noch nicht fertig summiert", e.Text)
		}
		if e.Kind == "CALL" && (strings.HasPrefix(e.Text, "strings.") || (e.Text == "copy" || e.Text == "fill" || e.Text == "append") && g.funcs[e.Text] == nil) {
			for k, a := range e.Args {
				v, ok := outer(a.Text)
				if a.Kind == "IDENT" && ok && (v.typ == "builder" || v.typ == "reader" || k == 0 && !strings.HasPrefix(e.Text, "strings.")) {
					fail(e.Line, "%s darf in par for nicht verändert werden", a.Text)
				}
				if a.Kind == "IDENT" && g.changesGlobals[a.Text] {
					fail(e.Line, "%s ändert globale Variablen und geht nicht in par for", a.Text)
				}
			}
		}
		if e.Kind == "CALL" {
			if v, ok := outer(e.Text); ok && isFunc(v.typ) {
				fail(e.Line, "Funktionen aus Variablen gehen nicht in par for")
			}
			if f := g.funcs[e.Text]; f != nil {
				for _, p := range f.Params {
					if isFunc(p.Type) {
						fail(e.Line, "%s bekommt eine Funktion und geht nicht in par for", e.Text)
					}
				}
			}
		}
		if e.Kind == "RECV" || e.Kind == "CALL" && (e.Text == "sync.Wait" || e.Text == "close" && g.funcs["close"] == nil) {
			fail(e.Line, "Channels und sync.Wait gehen nicht in par for")
		}
		if (e.Kind == "CALL" || e.Kind == "IDENT") && g.usesChannels[e.Text] {
			fail(e.Line, "%s benutzt Channels oder go und geht nicht in par for", e.Text)
		}
		if e.Kind == "CALL" && g.changesGlobals[e.Text] {
			fail(e.Line, "%s ändert globale Variablen und geht nicht in par for", e.Text)
		}
		if e.Kind == "CALL" && e.Text == "delete" && len(e.Args) > 0 {
			if _, ok := outer(e.Args[0].Text); ok {
				fail(e.Line, "delete geht in par for nicht")
			}
		}
		if e.Kind == "NEW" || e.Kind == "CALL" && e.Text == "free" {
			fail(e.Line, "new und free gehen in par for nicht")
		}
		if e.Kind == "UNARY" && e.Text == "&" {
			fail(e.Line, "Zeiger gehen in par for nicht")
		}
		if e.Kind == "METHOD" {
			for name, f := range g.funcs {
				if strings.HasSuffix(name, "."+e.Text) && (isPointer(f.Params[0].Type) || g.changesGlobals[name]) {
					if _, ok := outer(root(e.Args[0])); ok {
						fail(e.Line, "%s kann sein Objekt ändern und geht in par for nur mit eigenen Variablen", e.Text)
					}
				}
			}
		}
		if e.Kind == "IDENT" || e.Kind == "INDEX" {
			if v, ok := outer(e.Text); ok && g.hasPointer(strings.TrimSuffix(v.typ, "[]")) {
				fail(e.Line, "%s enthält Zeiger und geht in par for nicht", e.Text)
			}
			use(e.Text)
		}
	})
	// Veränderte Arrays dürfen nur an der eigenen Stelle gelesen werden.
	walk(s.Body, func(*Stmt) {}, func(e *Expr) {
		if e.Kind == "INDEX" && written[e.Text] && (e.Args[0].Kind != "IDENT" || e.Args[0].Text != i) {
			fail(e.Line, "%s wird verändert, lies nur %s[%s]", e.Text, e.Text, i)
		}
		if e.Kind != "CALL" && e.Kind != "METHOD" || e.Text == "len" {
			return
		}
		for k, a := range e.Args {
			v, ok := outer(a.Text)
			if ok && isRef(v.typ) && a.Kind == "IDENT" {
				if f := g.funcs[e.Text]; f != nil && k < len(f.Params) && !f.Params[k].Const {
					fail(e.Line, "%s darf in par for nicht verändert werden", a.Text)
				}
			}
			if a.Kind != "IDENT" || !ok || v.size == "" {
				continue
			}
			f := g.funcs[e.Text]
			if e.Kind == "METHOD" {
				for name, m := range g.funcs {
					if strings.HasSuffix(name, "."+e.Text) {
						f = m
					}
				}
			}
			if written[a.Text] || f == nil || k >= len(f.Params) || !f.Params[k].Const {
				fail(e.Line, "%s darf in par for nicht an %s übergeben werden", a.Text, e.Text)
			}
		}
	})
	return i, used
}

func (g *gen) parFor(s *Stmt) {
	i, used := g.parCheck(s)
	lt, lo := g.value(s.Init.Value)
	ht, hi := g.value(s.Value.Args[1])
	if lt != "int" || ht != "int" {
		fail(s.Line, "die Grenzen von par for müssen int sein")
	}

	// Alles, was die Schleife von außen braucht, kommt in ein Paket (ctx).
	var types, values []string
	var vars []variable
	for _, name := range used {
		v := g.lookup(name, s.Line)
		vars = append(vars, v)
		if isRef(v.typ) {
			types, values = append(types, "ptr"), append(values, v.ptr)
		} else if v.size != "" {
			types, values = append(types, "ptr", "i32"), append(values, v.ptr, v.size)
		} else {
			types = append(types, llType[v.typ])
			values = append(values, g.op("load %s, ptr %s", llType[v.typ], v.ptr))
		}
	}
	var sum variable
	if s.Reduce != "" {
		sum = g.lookup(s.Reduce, s.Line)
		if sum.constant || sum.size != "" || !isInt(sum.typ) && !isFloat(sum.typ) {
			fail(s.Line, "reduce braucht eine veränderbare int- oder float-Variable")
		}
		types, values = append(types, "ptr"), append(values, sum.ptr)
	}
	pack := "{ " + strings.Join(types, ", ") + " }"
	if len(types) == 0 {
		pack = "{ i8 }"
	}
	ctx := g.name("%ctx")
	fmt.Fprintf(&g.allocas, "  %s = alloca %s\n", ctx, pack)
	field := func(base string, k int) string {
		return g.op("getelementptr %s, ptr %s, i32 0, i32 %d", pack, base, k)
	}
	for k := range types {
		g.emit("store %s %s, ptr %s", types[k], values[k], field(ctx, k))
	}
	fn := g.name("@par")
	g.emit("call void @tachys_par(i32 %s, i32 %s, ptr %s, ptr %s)", lo, hi, fn, ctx)

	// Jetzt die Funktion für ein Häppchen der Schleife erzeugen.
	allocas, code := g.allocas.String(), g.code.String()
	scopes, owned := g.scopes, g.owned
	building := g.building
	g.building = map[string]string{}
	defer func() { g.building = building }()
	g.allocas.Reset()
	g.code.Reset()
	scope := map[string]variable{}
	g.scopes, g.owned = []map[string]variable{g.global, scope}, [][]string{nil}
	k := 0
	load := func() string {
		p := field("%ctx", k)
		k++
		return g.op("load %s, ptr %s", types[k-1], p)
	}
	for n, name := range used {
		v := vars[n]
		if isRef(v.typ) {
			v.ptr = load()
		} else if v.size != "" {
			v.ptr = load()
			v.size = load()
		} else {
			val := load()
			v.ptr = g.alloca(v.typ)
			g.emit("store %s %s, ptr %s", llType[v.typ], val, v.ptr)
			v.constant = true
		}
		scope[name] = v
	}
	var total, part string
	if s.Reduce != "" {
		total = load()
		part = g.alloca(sum.typ)
		g.emit("store %s %s, ptr %s", llType[sum.typ], g.zero(sum.typ), part)
		scope[s.Reduce] = variable{typ: sum.typ, ptr: part}
	}
	index := g.alloca("int")
	g.emit("store i32 %%lo, ptr %s", index)
	scope[i] = variable{typ: "int", ptr: index}
	head, body, done := g.name("head"), g.name("body"), g.name("done")
	g.emit("br label %%%s", head)
	g.label(head)
	now := g.op("load i32, ptr %s", index)
	g.emit("br i1 %s, label %%%s, label %%%s", g.op("icmp slt i32 %s, %%hi", now), body, done)
	g.label(body)
	loops := g.loops
	g.loops = []loop{{cont: "next.par", depth: 1, cdepth: 1}}
	g.block(s.Body)
	g.loops = loops
	g.emit("br label %%next.par")
	g.label("next.par")
	g.stmt(s.Post)
	g.emit("br label %%%s", head)
	g.label(done)
	if s.Reduce != "" {
		g.emit("call void @tachys_lock()")
		old := g.op("load %s, ptr %s", llType[sum.typ], total)
		mine := g.op("load %s, ptr %s", llType[sum.typ], part)
		_, v := g.binary("+", sum.typ, old, mine, s.Line)
		g.emit("store %s %s, ptr %s", llType[sum.typ], v, total)
		g.emit("call void @tachys_unlock()")
	}
	fmt.Fprintf(&g.extra, "define internal void %s(i32 %%lo, i32 %%hi, ptr %%ctx) #0 {\nentry:\n%s%s  ret void\n}\n\n", fn, g.allocas.String(), g.code.String())

	g.allocas.Reset()
	g.code.Reset()
	g.allocas.WriteString(allocas)
	g.code.WriteString(code)
	g.scopes, g.owned = scopes, owned
}

// hasPointer: enthält der Typ irgendwo einen Zeiger?
func (g *gen) hasPointer(t string) bool {
	if isPointer(t) {
		return true
	}
	if elem, _, ok := fixed(t); ok {
		return g.hasPointer(elem)
	}
	if s := g.structs[t]; s != nil {
		for _, f := range s.Fields {
			if g.hasPointer(f.Type) {
				return true
			}
		}
	}
	return false
}
