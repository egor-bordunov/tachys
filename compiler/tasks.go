// go f(x) und Channels. Sicher, weil Aufgaben nur Kopien und Channels bekommen.
package compiler

import (
	"fmt"
	"strings"
)

func isChan(t string) bool { return strings.HasPrefix(t, "chan:") }

func elemOf(t string) string { return strings.TrimPrefix(t, "chan:") }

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

func (g *gen) registerChan(t string, line int) {
	elem := elemOf(t)
	g.register(elem, line)
	if !g.copyable(elem) {
		fail(line, "durch einen Channel gehen nur Werte ohne Zeiger, Arrays und maps, nicht %s", elem)
	}
	llType[t] = "ptr"
}

func (g *gen) makeChan(e *Expr) (string, string) {
	g.register(e.Text, e.Line)
	t, n := g.value(e.Args[0])
	if t != "int" {
		fail(e.Line, "die Größe eines Channels ist ein int")
	}
	return e.Text, g.op("call ptr @chan_new(i64 %s, i32 %s)", sizeOf(llType[elemOf(e.Text)]), n)
}

func (g *gen) channel(e *Expr) (string, string) {
	t, v := g.value(e)
	if !isChan(t) {
		fail(e.Line, "<- geht nur mit einem Channel, nicht mit %s", t)
	}
	return t, v
}

func (g *gen) send(s *Stmt) {
	t, c := g.channel(s.Args[0])
	vt, v := g.typed(s.Value, elemOf(t))
	if vt != elemOf(t) {
		fail(s.Line, "der Channel nimmt %s, nicht %s", elemOf(t), vt)
	}
	p := g.alloca(vt)
	g.emit("store %s %s, ptr %s", llType[vt], v, p)
	g.emit("call void @chan_send(ptr %s, ptr %s)", c, p)
}

func (g *gen) receive(e *Expr) (string, string) {
	t, c := g.channel(e.Args[0])
	elem := elemOf(t)
	p := g.alloca(elem)
	g.emit("call void @chan_recv(ptr %s, ptr %s)", c, p)
	return elem, g.op("load %s, ptr %s", llType[elem], p)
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
