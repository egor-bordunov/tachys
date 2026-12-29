// Ganzzahlgrößen, char, globale Variablen und switch.
package compiler

import (
	"fmt"
	"strconv"
	"strings"
)

func isLiteral(e *Expr) bool {
	return e.Kind == "INT" || e.Kind == "FLOAT" || e.Kind == "UNARY" && e.Text == "-" && (e.Args[0].Kind == "INT" || e.Args[0].Kind == "FLOAT")
}

// base liest einen Typnamen, auch int:16.
func (p *parser) base(t Token) string {
	if t.Text == "func" {
		return p.funcType()
	}
	if t.Text == "chan" {
		elem := p.simpleType()
		if isChan(elem) || isFunc(elem) {
			fail(t.Line, "%s geht nicht durch einen Channel", elem)
		}
		return "chan:" + elem + ";" // ";" damit chan int[] nicht wie ein Array aussieht
	}
	if t.Text == "int" && p.peek().Text == ":" {
		p.next()
		n := p.next()
		switch n.Text {
		case "8", "16", "64":
			return "int:" + n.Text
		case "32":
			return "int"
		}
		fail(n.Line, "es gibt int:8, int:16, int:32 und int:64")
	}
	if (t.Text == "uint" || t.Text == "float") && p.peek().Text == ":" {
		p.next()
		n := p.next()
		switch {
		case n.Text == "32":
			return t.Text
		case n.Text == "64" || t.Text == "uint" && (n.Text == "8" || n.Text == "16"):
			return t.Text + ":" + n.Text
		}
		fail(n.Line, "es gibt float:32, float:64 und uint:8, uint:16, uint:32, uint:64")
	}
	return p.resolve(t.Text)
}

// global prüft, ob hier eine Variable statt einer Funktion steht.
func (p *parser) global() bool {
	if p.peek().Text == "const" {
		return true
	}
	mark := p.pos
	defer func() { p.pos = mark }()
	t := p.next()
	if !p.isType(t.Text) && t.Text != "map" {
		return false
	}
	p.base(t)
	for p.pos < len(p.toks) && p.peek().Kind != "END" && p.peek().Text != "=" && p.peek().Text != "(" {
		p.next()
	}
	return p.peek().Text != "("
}

type Case struct {
	Values []*Expr // switch: die Werte; select: Channel und ggf. Sendewert. Leer bei default
	Value  string  // select: Name für den empfangenen Wert
	Ok     string  // select: Name für "war offen"
	Body   []*Stmt
	Line   int
}

func (p *parser) switchStmt(s *Stmt) {
	s.Kind, s.Value = "SWITCH", p.condition()
	p.expect("{")
	def := false
	for p.skipEnds(); p.peek().Text != "}"; p.skipEnds() {
		t := p.next()
		c := &Case{Line: t.Line}
		switch {
		case t.Text == "case":
			c.Values = append(c.Values, p.expr(1))
			for p.peek().Text == "," {
				p.next()
				c.Values = append(c.Values, p.expr(1))
			}
		case t.Text == "default" && !def:
			def = true
		default:
			fail(t.Line, "case oder default erwartet, %q gefunden", t.Text)
		}
		p.expect(":")
		for p.skipEnds(); p.peek().Text != "case" && p.peek().Text != "default" && p.peek().Text != "}"; p.skipEnds() {
			c.Body = append(c.Body, p.stmt())
		}
		s.Cases = append(s.Cases, c)
	}
	p.expect("}")
}

// switch wie in Go: kein Durchfallen, break verlässt den switch.
func (g *gen) switchStmt(s *Stmt) {
	t, v := g.value(s.Value)
	if !isInt(t) && t != "char" && t != "string" && !g.enums[t] {
		fail(s.Line, "switch geht nicht mit %s", t)
	}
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
	var def *Case
	for _, c := range s.Cases {
		if c.Values == nil {
			def = c
			continue
		}
		body, next := g.name("case"), g.name("next")
		for i, e := range c.Values {
			ct, cv := g.typed(e, t)
			if ct != t {
				fail(c.Line, "case ist %s, switch ist %s", ct, t)
			}
			_, same := g.binary("==", t, v, cv, c.Line)
			other := next
			if i < len(c.Values)-1 {
				other = g.name("or")
			}
			g.emit("br i1 %s, label %%%s, label %%%s", same, body, other)
			if other != next {
				g.label(other)
			}
		}
		g.label(body)
		run(c)
		g.label(next)
	}
	if def != nil {
		run(def)
	} else {
		g.emit("br label %%%s", done)
	}
	g.label(done)
}

// convert wandelt zwischen Zahlen, char und string um.
func (g *gen) convert(e *Expr) (string, string) {
	to := e.Text
	if len(e.Args) != 1 {
		fail(e.Line, "%s braucht genau einen Wert", to)
	}
	if a := e.Args[0]; to == "string" && a.Kind == "IDENT" {
		if v := g.lookup(a.Text, a.Line); v.typ == "char[]" {
			return to, g.op("call ptr @str_from(ptr %s, i32 %s)", v.ptr, v.size)
		}
	}
	from, v := g.value(e.Args[0])
	if from == to {
		return to, v
	}
	if to == "string" && from == "char" {
		p := g.alloca("char")
		g.emit("store i8 %s, ptr %s", v, p)
		return to, g.op("call ptr @str_from(ptr %s, i32 1)", p)
	}
	bits := func(t string) int {
		switch {
		case t == "char":
			return 8
		case g.enums[t]:
			return 32
		}
		return intBits[t]
	}
	a, b := bits(from), bits(to)
	switch {
	case isFloat(to) && isFloat(from):
		op := "fpext"
		if to == "float" {
			op = "fptrunc"
		}
		return to, g.op("%s %s %s to %s", op, llType[from], v, llType[to])
	case isFloat(to) && (isInt(from) || from == "char"):
		op := "sitofp"
		if isUint(from) || from == "char" {
			op = "uitofp"
		}
		return to, g.op("%s %s %s to %s", op, llType[from], v, llType[to])
	case isFloat(from) && b > 0:
		return to, g.saturate(from, to, v)
	case a == 0 || b == 0:
		fail(e.Line, "%s kann %s nicht umwandeln", to, from)
	case a == b:
		return to, v
	case a > b:
		return to, g.op("trunc %s %s to %s", llType[from], v, llType[to])
	}
	return to, g.extend(from, v, llType[to])
}

func (g *gen) declareGlobals(list []*Stmt) {
	g.global = map[string]variable{}
	g.scopes = []map[string]variable{g.global}
	for _, s := range list {
		if s.Kind != "DECL" || s.Size != nil || isRef(s.Type) || isChan(s.Type) || isPointer(s.Type) || strings.HasSuffix(s.Type, "]") || strings.HasSuffix(s.Type, "[]") || g.structs[s.Type] != nil {
			fail(s.Line, "global gehen nur einfache Werte wie int, float, string oder enum")
		}
		if _, ok := g.global[s.Name]; ok {
			fail(s.Line, "%s ist schon deklariert", s.Name)
		}
		t, v := s.Type, ""
		switch e := s.Value; {
		case e == nil:
			v = g.zero(t)
		case e.Kind == "UNARY" && e.Text == "-" && (e.Args[0].Kind == "INT" || e.Args[0].Kind == "FLOAT"):
			t, v = g.typed(e.Args[0], s.Type)
			if isFloat(t) {
				f, _ := strconv.ParseFloat(e.Args[0].Text, 64)
				v = floatConstant(-f)
				if t == "float:64" {
					v = doubleConstant(-f)
				}
			} else {
				v = "-" + v
			}
		default:
			g.code.Reset()
			t, v = g.typed(e, s.Type)
			if g.code.Len() > 0 {
				fail(s.Line, "%s braucht einen festen Wert", s.Name)
			}
		}
		if t != s.Type {
			fail(s.Line, "%s ist %s, der Wert ist %s", s.Name, s.Type, t)
		}
		fmt.Fprintf(&g.globals, "@g.%s = global %s %s\n", s.Name, llType[t], v)
		g.global[s.Name] = variable{typ: t, ptr: "@g." + s.Name, constant: s.Const}
	}
}

// writers findet Funktionen, die globale Variablen ändern (verboten in par for).
func (g *gen) writers(funcs []*Func) map[string]bool {
	out := map[string]bool{}
	for changed := true; changed; {
		changed = false
		for _, f := range funcs {
			local := map[string]bool{}
			for _, p := range f.Params {
				local[p.Name] = true
			}
			walk(f.Body, func(s *Stmt) {
				if s.Kind == "DECL" {
					local[s.Name] = true
				}
			}, func(*Expr) {})
			writes := false
			walk(f.Body, func(s *Stmt) {
				if _, ok := g.global[s.Name]; ok && s.Kind == "ASSIGN" && !local[s.Name] {
					writes = true
				}
			}, func(e *Expr) {
				if e.Kind == "UNARY" && e.Text == "&" {
					if name := root(e.Args[0]); !local[name] && g.global[name].ptr != "" {
						writes = true
					}
				}
				if e.Kind == "METHOD" {
					for name := range out {
						if strings.HasSuffix(name, "."+e.Text) {
							writes = true
						}
					}
				}
				calls(e, funcs, func(name string) {
					if out[name] {
						writes = true
					}
				})
			})
			if writes && !out[f.Name] {
				out[f.Name], changed = true, true
			}
		}
	}
	return out
}
