// Mehrere Rückgabewerte, range, defer, Generics und Funktionen als Werte.
package compiler

import (
	"fmt"
	"strings"
)

func isFunc(t string) bool { return strings.HasPrefix(t, "func(") }

// signature zerlegt "func(int,string)bool".
func signature(t string) ([]string, string) {
	depth, start := 0, 5
	var params []string
	for i := 4; i < len(t); i++ {
		switch t[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				if i > start {
					params = append(params, t[start:i])
				}
				return params, t[i+1:]
			}
		case ',':
			if depth == 1 {
				params = append(params, t[start:i])
				start = i + 1
			}
		}
	}
	return nil, "void"
}

func funcType(f *Func) string {
	var params []string
	for _, p := range f.Params {
		params = append(params, p.Type)
	}
	return "func(" + strings.Join(params, ",") + ")" + f.Ret
}

// simpleType liest einen Typ ohne feste Größe, für func(...) und (a, b).
func (p *parser) simpleType() string {
	t := p.next()
	if !p.isType(t.Text) && t.Text != "map" {
		fail(t.Line, "Typ erwartet, %q gefunden", t.Text)
	}
	if t.Text == "map" {
		return p.mapType()
	}
	typ, size := p.typ(p.base(t))
	if size != nil {
		fail(t.Line, "hier steht keine Größe")
	}
	return typ
}

func (p *parser) funcType() string {
	p.expect("(")
	var params []string
	for p.peek().Text != ")" {
		params = append(params, p.simpleType())
		if p.peek().Text != "," {
			break
		}
		p.next()
	}
	p.expect(")")
	ret := "void"
	if t := p.peek(); t.Text == "void" {
		p.next()
	} else if p.isType(t.Text) {
		ret = p.simpleType()
	}
	return "func(" + strings.Join(params, ",") + ")" + ret
}

// tuple macht aus (int, string) ein verstecktes struct.
func (p *parser) tuple() string {
	var types []string
	for {
		types = append(types, p.simpleType())
		if p.peek().Text != "," {
			break
		}
		p.next()
	}
	p.expect(")")
	key := strings.Join(types, ";")
	if name := p.tuples[key]; name != "" {
		return name
	}
	name := fmt.Sprintf("tuple%d", len(p.tuples)+1)
	s := &StructDef{Name: name, Line: p.peek().Line}
	for i, t := range types {
		if strings.HasSuffix(t, "]") || isMap(t) {
			fail(s.Line, "Arrays und maps gehen nicht als einer von mehreren Rückgabewerten")
		}
		s.Fields = append(s.Fields, Field{t, fmt.Sprintf("f%d", i)})
	}
	p.tuples[key], p.types[name] = name, true
	p.prog.Structs = append(p.prog.Structs, s)
	return name
}

func (p *parser) hidden() string {
	p.temp++
	return fmt.Sprintf("tmp_%d", p.temp)
}

// unpack: "int q, string err = f()" oder "q, err = f()".
func (p *parser) unpack(first *Stmt) *Stmt {
	targets := []*Stmt{first}
	for p.peek().Text == "," {
		p.next()
		s := &Stmt{Line: first.Line}
		t := p.peek()
		if first.Kind == "DECL" {
			s.Kind, s.Type = "DECL", p.simpleType()
			s.Name = p.name().Text
		} else {
			s.Kind, s.Op = "ASSIGN", "="
			if t.Text == "_" {
				p.next()
				s.Name = "_"
			} else {
				lvalue(s, p.expr(8))
			}
		}
		targets = append(targets, s)
	}
	p.expect("=")
	tmp := p.hidden()
	all := &Stmt{Kind: "MULTI", Line: first.Line}
	value := p.expr(1)
	if value.Kind == "RECV" { // v, ok = <-c
		if len(targets) != 2 {
			fail(first.Line, "links von <-c stehen höchstens zwei Namen: Wert und ok")
		}
		tmpOk := p.hidden()
		all.Body = []*Stmt{{Kind: "RECV2", Name: tmp, Reduce: tmpOk, Value: value, Line: first.Line}}
		for i, s := range targets {
			if s.Name != "_" {
				s.Value = &Expr{Kind: "IDENT", Text: []string{tmp, tmpOk}[i], Line: s.Line}
				all.Body = append(all.Body, s)
			}
		}
		return all
	}
	all.Body = []*Stmt{{Kind: "DECL", Name: tmp, Value: value, Line: first.Line, Count: len(targets)}}
	for i, s := range targets {
		if s.Name == "_" {
			continue
		}
		s.Value = &Expr{Kind: "FIELD", Text: fmt.Sprintf("f%d", i), Args: []*Expr{{Kind: "IDENT", Text: tmp, Line: s.Line}}, Line: s.Line}
		all.Body = append(all.Body, s)
	}
	return all
}

// isRange prüft, ob im Kopf der for-Schleife "range" steht.
func (p *parser) isRange() bool {
	for i := p.pos; i < len(p.toks) && i < p.pos+6; i++ {
		if p.toks[i].Text == "range" {
			return true
		}
	}
	return false
}

// rangeLoop macht aus "i, v := range a" eine normale for-Schleife.
func (p *parser) rangeLoop(s *Stmt) {
	first := p.name()
	index, value := "", first.Text
	if p.peek().Text == "," {
		p.next()
		index, value = first.Text, p.name().Text
	}
	p.expect(":")
	p.expect("=")
	p.expect("range")
	list := p.name()
	p.expect(")")
	if index == "" || index == "_" {
		index = p.hidden()
	}
	id := func(name string) *Expr { return &Expr{Kind: "IDENT", Text: name, Line: s.Line} }
	s.Init = &Stmt{Kind: "DECL", Type: "int", Name: index, Value: &Expr{Kind: "INT", Text: "0", Line: s.Line}, Line: s.Line}
	s.Value = &Expr{Kind: "BINARY", Text: "<", Args: []*Expr{id(index), {Kind: "CALL", Text: "len", Args: []*Expr{id(list.Text)}, Line: s.Line}}, Line: s.Line}
	s.Post = &Stmt{Kind: "ASSIGN", Name: index, Op: "++", Line: s.Line}
	s.Body = p.block()
	// Ist es ein Channel, nimmt der Codegenerator diese Angaben.
	s.RangeList, s.RangeValue, s.RangeIndex, s.Else = list.Text, value, first.Text != value, s.Body
	if value != "_" {
		element := &Stmt{Kind: "DECL", Name: value, Value: &Expr{Kind: "INDEX", Text: list.Text, Args: []*Expr{id(index)}, Line: s.Line}, Line: s.Line}
		s.Body = append([]*Stmt{element}, s.Body...)
	}
}

// ---- Generics: T max[T](T a, T b) ----

type generic struct {
	params     []string
	start, end int
}

func (p *parser) scanGenerics() {
	depth := 0
	for i := 0; i+3 < len(p.toks); i++ {
		switch p.toks[i].Text {
		case "{":
			depth++
		case "}":
			depth--
		}
		if depth != 0 || p.toks[i].Kind != "IDENT" || p.toks[i+1].Text != "[" || p.toks[i+2].Kind != "IDENT" {
			continue
		}
		var params []string
		j := i + 2
		for p.toks[j].Kind == "IDENT" {
			params = append(params, p.toks[j].Text)
			j++
			if p.toks[j].Text != "," {
				break
			}
			j++
		}
		if p.toks[j].Text != "]" || p.toks[j+1].Text != "(" {
			continue
		}
		start := i
		for start > 0 && p.toks[start-1].Kind != "END" && p.toks[start-1].Text != "}" {
			start--
		}
		end, open := j, 0
		for ; end < len(p.toks)-1; end++ {
			if p.toks[end].Text == "{" {
				open++
			} else if p.toks[end].Text == "}" {
				if open--; open == 0 {
					end++
					break
				}
			}
		}
		p.generics[p.toks[i].Text] = &generic{params, start, end}
		i = end - 1
	}
}

// instantiate baut für max[int] eine eigene Funktion.
func (p *parser) instantiate(name Token) string {
	g := p.generics[name.Text]
	p.expect("[")
	var args []string
	for {
		args = append(args, p.simpleType())
		if p.peek().Text != "," {
			break
		}
		p.next()
	}
	p.expect("]")
	if len(args) != len(g.params) {
		fail(name.Line, "%s braucht %d Typen", name.Text, len(g.params))
	}
	clean := func(r rune) rune {
		if r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return '.'
	}
	inst := name.Text + "__" + strings.Map(clean, strings.Join(args, "_"))
	if p.done[inst] {
		return inst
	}
	p.done[inst] = true
	mark, old := p.pos, map[string]string{}
	for i, t := range g.params {
		old[t] = p.alias[t]
		p.alias[t] = args[i]
	}
	p.pos = g.start
	f := p.function()
	f.Name = inst
	p.prog.Funcs = append(p.prog.Funcs, f)
	p.pos = mark
	for t, a := range old {
		if a == "" {
			delete(p.alias, t)
		} else {
			p.alias[t] = a
		}
	}
	return inst
}

// ---- Codegenerator ----

type deferred struct {
	stmt   *Stmt
	scopes []map[string]variable
}

// release führt eine Aufräumarbeit am Ende eines Blocks aus.
func (g *gen) release(o string) {
	var n int
	if _, err := fmt.Sscanf(o, "defer:%d", &n); err != nil {
		g.emit("%s", o)
		return
	}
	d := g.deferred[n]
	scopes := g.scopes
	g.scopes = d.scopes
	g.stmt(d.stmt)
	g.scopes = scopes
}

// funcCall ruft eine Funktion auf, die in einer Variable steckt.
func (g *gen) funcCall(e *Expr, v variable) (string, string) {
	params, ret := signature(v.typ)
	if len(params) != len(e.Args) {
		fail(e.Line, "%s braucht %d Werte", e.Text, len(params))
	}
	var args []string
	for i, a := range e.Args {
		t, x := g.typed(a, params[i])
		if t != params[i] {
			fail(e.Line, "%s erwartet %s, nicht %s", e.Text, params[i], t)
		}
		args = append(args, llType[t]+" "+x)
	}
	fn := g.notNull(g.op("load ptr, ptr %s", v.ptr), e.Line)
	code := fmt.Sprintf("call %s %s(%s)", llType[ret], fn, strings.Join(args, ", "))
	if ret == "void" {
		g.emit("%s", code)
		return "void", ""
	}
	return ret, g.op("%s", code)
}

func (g *gen) registerFunc(t string, line int) {
	params, ret := signature(t)
	for _, x := range append(params, ret) {
		if strings.HasSuffix(x, "]") || isMap(x) {
			fail(line, "Funktionen als Werte gehen nicht mit Arrays oder maps")
		}
		g.register(x, line)
	}
	llType[t] = "ptr"
}

func (p *parser) genericAt(pos int) int {
	for _, g := range p.generics {
		if g.start == pos {
			return g.end
		}
	}
	return 0
}
