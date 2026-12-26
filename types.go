// struct, enum und typedef.
package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Field struct{ Type, Name string }

type StructDef struct {
	Name   string
	Fields []Field
	Line   int
}

type EnumDef struct {
	Name   string
	Values []string
	Line   int
}

type Program struct {
	Funcs   []*Func
	Globals []*Stmt
	Structs []*StructDef
	Enums   []*EnumDef
}

// ---- Parser ----

func (p *parser) isType(s string) bool {
	return isType(s) || p.types[s] || p.alias[s] != ""
}

// resolve ersetzt einen typedef-Namen durch den echten Typ.
func (p *parser) resolve(s string) string {
	for n := 0; p.alias[s] != ""; n++ {
		if n > len(p.alias) {
			fail(p.peek().Line, "typedef %s zeigt auf sich selbst", s)
		}
		s = p.alias[s]
	}
	return s
}

// scanTypes sammelt vorab alle Typnamen, damit die Reihenfolge egal ist.
func (p *parser) scanTypes() {
	at := func(i int) Token {
		if i < len(p.toks) {
			return p.toks[i]
		}
		return Token{Kind: "EOF"}
	}
	for i, t := range p.toks {
		switch {
		case (t.Text == "struct" || t.Text == "enum") && at(i+1).Kind == "IDENT":
			p.types[at(i+1).Text] = true
		case t.Text == "typedef" && (at(i+1).Text == "struct" || at(i+1).Text == "enum"):
			// typedef struct { ... } Name
			depth := 0
			for j := i + 2; j < len(p.toks); j++ {
				if p.toks[j].Text == "{" {
					depth++
				}
				if p.toks[j].Text == "}" {
					if depth--; depth == 0 {
						p.types[at(j+1).Text] = true
						break
					}
				}
			}
		case t.Text == "typedef" && at(i+2).Text == ":":
			p.alias[at(i+4).Text] = at(i+1).Text + ":" + at(i+3).Text
		case t.Text == "typedef":
			p.alias[at(i+2).Text] = at(i + 1).Text
		}
	}
}

func (p *parser) name() Token {
	t := p.next()
	if t.Kind != "IDENT" {
		fail(t.Line, "Name erwartet, %q gefunden", t.Text)
	}
	return t
}

func (p *parser) structBody(s *StructDef) {
	p.expect("{")
	for p.skipEnds(); p.peek().Text != "}"; p.skipEnds() {
		t := p.next()
		typ := p.base(t)
		if !p.isType(t.Text) || typ == "file" {
			fail(t.Line, "%q geht nicht als Typ eines Feldes", t.Text)
		}
		n := p.name()
		s.Fields = append(s.Fields, Field{typ, n.Text})
		if end := p.peek(); end.Kind != "END" && end.Text != "}" {
			fail(end.Line, "jedes Feld braucht eine eigene Zeile")
		}
	}
	p.expect("}")
	if len(s.Fields) == 0 {
		fail(s.Line, "ein struct braucht mindestens ein Feld")
	}
}

func (p *parser) enumBody(e *EnumDef) {
	p.expect("{")
	for p.skipEnds(); p.peek().Text != "}"; p.skipEnds() {
		e.Values = append(e.Values, p.name().Text)
		p.skipEnds()
		if p.peek().Text == "," {
			p.next()
		}
	}
	p.expect("}")
	if len(e.Values) == 0 {
		fail(e.Line, "ein enum braucht mindestens einen Wert")
	}
}

// typeDecl liest struct, enum oder typedef auf oberster Ebene.
func (p *parser) typeDecl(prog *Program) {
	t := p.next()
	typedef := t.Text == "typedef"
	if typedef {
		if k := p.peek().Text; k != "struct" && k != "enum" {
			old := p.next()
			p.base(old)
			n := p.name()
			if !p.isType(old.Text) || p.resolve(old.Text) == "file" || p.peek().Text == "[" {
				fail(n.Line, "typedef geht mit int, float, bool, string, struct und enum")
			}
			return
		}
		t = p.next()
	}
	name := ""
	if !typedef || p.peek().Kind == "IDENT" {
		name = p.name().Text
	}
	s, e := &StructDef{Line: t.Line}, &EnumDef{Line: t.Line}
	if t.Text == "struct" {
		p.structBody(s)
	} else {
		p.enumBody(e)
	}
	if typedef {
		n := p.name().Text
		if name != "" && name != n {
			p.alias[name] = n
		}
		name = n
	}
	if t.Text == "struct" {
		s.Name = name
		prog.Structs = append(prog.Structs, s)
	} else {
		e.Name = name
		prog.Enums = append(prog.Enums, e)
	}
}

// ---- Codegenerator ----

type enumValue struct {
	typ string
	n   int
}

// declareTypes prüft alle Typen und liefert ihre LLVM-Definitionen.
func (g *gen) declareTypes(prog *Program) string {
	g.structs, g.enums, g.values = map[string]*StructDef{}, map[string]bool{}, map[string]enumValue{}
	var out strings.Builder
	claim := func(name string, line int) {
		if _, ok := llType[name]; ok {
			fail(line, "den Typ %s gibt es schon", name)
		}
	}
	for _, e := range prog.Enums {
		claim(e.Name, e.Line)
		llType[e.Name], g.enums[e.Name] = "i32", true
		var names []string
		for i, v := range e.Values {
			if _, ok := g.values[v]; ok {
				fail(e.Line, "den enum-Wert %s gibt es schon", v)
			}
			g.values[v] = enumValue{e.Name, i}
			names = append(names, "ptr "+g.text(v))
		}
		fmt.Fprintf(&out, "@enum.%s = private constant [%d x ptr] [%s]\n", e.Name, len(names), strings.Join(names, ", "))
	}
	for _, s := range prog.Structs {
		claim(s.Name, s.Line)
		llType[s.Name], g.structs[s.Name] = "%t."+s.Name, s
	}
	var check func(s *StructDef, open map[string]bool)
	check = func(s *StructDef, open map[string]bool) {
		if open[s.Name] {
			fail(s.Line, "%s enthält sich selbst", s.Name)
		}
		open[s.Name] = true
		for _, f := range s.Fields {
			if inner := g.structs[f.Type]; inner != nil {
				check(inner, open)
			}
		}
		delete(open, s.Name)
	}
	for _, s := range prog.Structs {
		check(s, map[string]bool{})
		seen := map[string]bool{}
		var types []string
		for _, f := range s.Fields {
			if seen[f.Name] {
				fail(s.Line, "Feld %s ist doppelt", f.Name)
			}
			seen[f.Name] = true
			types = append(types, llType[f.Type])
		}
		fmt.Fprintf(&out, "%%t.%s = type { %s }\n", s.Name, strings.Join(types, ", "))
	}
	return out.String()
}

func (g *gen) field(typ, name string, line int) (int, string) {
	s := g.structs[typ]
	if s == nil {
		fail(line, "%s ist kein struct und hat kein Feld %s", typ, name)
	}
	for i, f := range s.Fields {
		if f.Name == name {
			return i, f.Type
		}
	}
	fail(line, "%s hat kein Feld %s", typ, name)
	return 0, ""
}

// zero ist der Startwert eines Typs als LLVM-Konstante.
func (g *gen) zero(t string) string {
	switch {
	case t == "float":
		return "0.0"
	case t == "bool":
		return "false"
	case t == "string":
		return g.text("")
	case isInt(t) || t == "char" || g.enums[t]:
		return "0"
	}
	s := g.structs[t]
	var parts []string
	for _, f := range s.Fields {
		parts = append(parts, llType[f.Type]+" "+g.zero(f.Type))
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

// typed ist wie value, versteht aber {...}, wenn ein struct erwartet wird.
func (g *gen) typed(e *Expr, want string) (string, string) {
	if isInt(want) && want != "int" && isLiteral(e) {
		text := e.Text
		if e.Kind == "UNARY" {
			text = "-" + e.Args[0].Text
		}
		if _, err := strconv.ParseInt(text, 10, intBits[want]); err != nil {
			fail(e.Line, "%s passt nicht in %s", text, want)
		}
		return want, text
	}
	s := g.structs[want]
	if s == nil || e.Kind != "LIST" {
		return g.value(e)
	}
	v := g.zero(want)
	if len(e.Args) == 0 {
		return want, v
	}
	if e.Text == "map" || len(e.Args) != len(s.Fields) {
		fail(e.Line, "%s braucht {} oder %d Werte", want, len(s.Fields))
	}
	for i, a := range e.Args {
		f := s.Fields[i]
		t, x := g.typed(a, f.Type)
		if t != f.Type {
			fail(e.Line, "Feld %s ist %s, der Wert ist %s", f.Name, f.Type, t)
		}
		v = g.op("insertvalue %s %s, %s %s, %d", llType[want], v, llType[t], x, i)
	}
	return want, v
}

func (g *gen) enumName(t, v string) string {
	at := g.op("getelementptr ptr, ptr @enum.%s, i32 %s", t, v)
	return g.op("load ptr, ptr %s", at)
}
