// par for: die Schleife wird zu einer eigenen Funktion, die auf allen Kernen läuft.
package main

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
		walk([]*Stmt{s.Init, s.Post}, stmt, expr)
		walk(s.Body, stmt, expr)
		walk(s.Else, stmt, expr)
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
		if _, ok := outer(name); ok && !seen[name] {
			seen[name] = true
			used = append(used, name)
		}
	}
	walk(s.Body, func(t *Stmt) {
		switch t.Kind {
		case "RETURN":
			fail(t.Line, "return geht nicht in par for")
		case "DECL":
			if _, ok := outer(t.Name); ok || t.Name == i {
				fail(t.Line, "%s gibt es schon außerhalb der Schleife", t.Name)
			}
		case "ASSIGN":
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
		if e.Kind == "IDENT" || e.Kind == "INDEX" {
			use(e.Text)
		}
	})
	// Veränderte Arrays dürfen nur an der eigenen Stelle gelesen werden.
	walk(s.Body, func(*Stmt) {}, func(e *Expr) {
		if e.Kind == "INDEX" && written[e.Text] && (e.Args[0].Kind != "IDENT" || e.Args[0].Text != i) {
			fail(e.Line, "%s wird verändert, lies nur %s[%s]", e.Text, e.Text, i)
		}
		if e.Kind != "CALL" || e.Text == "len" {
			return
		}
		for k, a := range e.Args {
			v, ok := outer(a.Text)
			if ok && v.typ == "map" && a.Kind == "IDENT" {
				if f := g.funcs[e.Text]; f != nil && k < len(f.Params) && !f.Params[k].Const {
					fail(e.Line, "%s darf in par for nicht verändert werden", a.Text)
				}
			}
			if a.Kind != "IDENT" || !ok || v.size == "" {
				continue
			}
			f := g.funcs[e.Text]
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
		if v.typ == "map" {
			types, values = append(types, "ptr"), append(values, v.ptr)
		} else if v.size != "" {
			types, values = append(types, "ptr", "i32"), append(values, v.ptr, v.size)
		} else {
			types = append(types, llType[v.typ])
			values = append(values, g.op("load %s, ptr %s", llType[v.typ], v.ptr))
		}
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
	g.allocas.Reset()
	g.code.Reset()
	scope := map[string]variable{}
	g.scopes, g.owned = []map[string]variable{scope}, [][]string{nil}
	k := 0
	load := func() string {
		p := field("%ctx", k)
		k++
		return g.op("load %s, ptr %s", types[k-1], p)
	}
	for n, name := range used {
		v := vars[n]
		if v.typ == "map" {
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
	g.loops = []loop{{"", "next.par", 1}}
	g.block(s.Body)
	g.loops = loops
	g.emit("br label %%next.par")
	g.label("next.par")
	g.stmt(s.Post)
	g.emit("br label %%%s", head)
	g.label(done)
	fmt.Fprintf(&g.extra, "define internal void %s(i32 %%lo, i32 %%hi, ptr %%ctx) {\nentry:\n%s%s  ret void\n}\n\n", fn, g.allocas.String(), g.code.String())

	g.allocas.Reset()
	g.code.Reset()
	g.allocas.WriteString(allocas)
	g.code.WriteString(code)
	g.scopes, g.owned = scopes, owned
}
