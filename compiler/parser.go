// Parser: baut aus den Tokens den Syntaxbaum.
package compiler

import (
	"fmt"
	"strings"
)

type Expr struct {
	Kind string // STRING, INT, FLOAT, BOOL, IDENT, UNARY, BINARY, CALL, INDEX, FIELD, AT, METHOD, NEW, NULL, LIST
	Text string // Wert, Name oder Operator
	Args []*Expr
	Line int
}

type Stmt struct {
	Kind       string // DECL, ASSIGN, PRINT, IF, LOOP, BLOCK, CALL, RETURN
	Type, Name string
	Op         string // bei ASSIGN: =, +=, -=, *=, /=, ++, --
	Value      *Expr  // Wert oder Bedingung
	Args       []*Expr
	Init, Post *Stmt  // Kopf der for-Schleife
	Index      *Expr  // x[Index] = ...
	Size       *Expr  // float[Size] x
	Path       []Step // x.a[1].b = ...
	Deref      bool   // *p = ...
	Const      bool
	Par        bool
	RangeList  string // for (v := range name)
	RangeValue string
	RangeIndex bool
	Unsafe     bool
	Cases      []*Case
	Count      int    // Zahl der erwarteten Rückgabewerte
	Reduce     string // par for ... reduce(+: name)
	Body, Else []*Stmt
	Line       int
}

// Höhere Zahl bindet stärker.
var precedence = map[string]int{
	"||": 1, "&&": 2, "==": 3, "!=": 3,
	"<": 4, "<=": 4, ">": 4, ">=": 4,
	"+": 5, "-": 5, "|": 5, "^": 5, "*": 6, "/": 6, "%": 6, "&": 6, "<<": 6, ">>": 6,
}

type Param struct {
	Type, Name string
	Const      bool
}

type Func struct {
	Ret, Name string
	Params    []Param
	Body      []*Stmt
	Line      int
}

func isType(s string) bool {
	return s == "int" || s == "uint" || s == "float" || s == "bool" || s == "string" || s == "file" || s == "func" || s == "chan" || s == "builder" || s == "reader" || s == "char"
}

type parser struct {
	imports  map[string]bool
	toks     []Token
	pos      int
	eofs     int
	types    map[string]bool
	alias    map[string]string
	prog     *Program
	tuples   map[string]string
	generics map[string]*generic
	done     map[string]bool
	temp     int
}

func (p *parser) peek() Token { return p.toks[p.pos] }

func (p *parser) next() Token {
	t := p.toks[p.pos]
	if t.Kind != "EOF" {
		p.pos++
	} else if p.eofs++; p.eofs > 1000 { // keine Endlosschleife bei kaputtem Code
		fail(t.Line, "unerwartetes Ende der Datei")
	}
	return t
}

func (p *parser) skipEnds() {
	for p.peek().Kind == "END" {
		p.next()
	}
}

// Fehler werden per panic nach oben gereicht und in Parse gefangen.
func fail(line int, format string, args ...any) {
	panic(fmt.Errorf("Zeile %d: %s", line, fmt.Sprintf(format, args...)))
}

func (p *parser) expect(text string) {
	p.skipEnds()
	if t := p.next(); t.Text != text {
		fail(t.Line, "%q erwartet, %q gefunden", text, t.Text)
	}
}

func (p *parser) expr(min int) *Expr {
	t := p.next()
	var left *Expr
	switch {
	case headers[t.Text] && p.peek().Text == "." && constants[t.Text+"."+p.toks[p.pos+1].Text] != nil:
		p.need(t)
		p.next()
		c := *constants[t.Text+"."+p.next().Text]
		c.Line = t.Line
		left = &c
	case t.Text == "os" && p.peek().Text == "." && p.toks[p.pos+1].Text == "Args" && p.toks[p.pos+2].Text != "(":
		p.need(t)
		p.next()
		p.next()
		left = &Expr{Kind: "CALL", Text: "os.Args", Line: t.Line}
	case headers[t.Text] && p.peek().Text == ".":
		if !p.imports[t.Text] {
			fail(t.Line, "import %q fehlt", t.Text)
		}
		p.next()
		name := p.next()
		p.expect("(")
		left = &Expr{Kind: "CALL", Text: t.Text + "." + name.Text, Args: p.list(")"), Line: t.Line}
	case (t.Text == "int" || t.Text == "uint" || t.Text == "float" || t.Text == "char" || t.Text == "string") && (p.peek().Text == "(" || p.peek().Text == ":"):
		name := t.Text
		if name == "int" || name == "uint" || name == "float" {
			name = p.base(t)
		}
		p.expect("(")
		left = &Expr{Kind: "CALL", Text: name, Args: p.list(")"), Line: t.Line}
	case (t.Text == "malloc" || t.Text == "sizeof") && p.peek().Text == "(":
		p.next()
		k := p.next()
		if !p.isType(k.Text) {
			fail(k.Line, "%s braucht zuerst einen Typ", t.Text)
		}
		typ := p.base(k)
		for p.peek().Text == "*" {
			p.next()
			typ += "*"
		}
		left = &Expr{Kind: strings.ToUpper(t.Text), Text: typ, Line: t.Line}
		if t.Text == "malloc" {
			p.expect(",")
			left.Args = []*Expr{p.expr(1)}
		}
		p.expect(")")
	case t.Text == "<-":
		left = &Expr{Kind: "RECV", Args: []*Expr{p.expr(7)}, Line: t.Line}
	case t.Text == "make" && p.peek().Text == "(" && p.toks[p.pos+1].Text == "chan":
		p.next()
		typ := p.base(p.next())
		left = &Expr{Kind: "MAKECHAN", Text: typ, Line: t.Line}
		if p.peek().Text == "," {
			p.next()
			left.Args = []*Expr{p.expr(1)}
		}
		p.expect(")")
	case t.Text == "new" && p.peek().Text == "(":
		p.next()
		k := p.next()
		if !p.isType(k.Text) {
			fail(k.Line, "new braucht einen Typ")
		}
		typ := p.base(k)
		p.expect(")")
		left = &Expr{Kind: "NEW", Text: typ, Line: t.Line}
	case t.Text == "null":
		left = &Expr{Kind: "NULL", Text: "null", Line: t.Line}
	case t.Kind == "IDENT" && p.generics[t.Text] != nil && p.peek().Text == "[":
		name := p.instantiate(t)
		p.expect("(")
		left = &Expr{Kind: "CALL", Text: name, Args: p.list(")"), Line: t.Line}
	case t.Text == "map":
		fail(t.Line, "map gibt es nur als map[string]int")
	case t.Kind == "IDENT" && p.peek().Text == "(":
		p.expect("(")
		left = &Expr{Kind: "CALL", Text: t.Text, Args: p.list(")"), Line: t.Line}
	case t.Kind == "IDENT" && p.peek().Text == "[":
		p.next()
		left = &Expr{Kind: "INDEX", Text: t.Text, Args: []*Expr{p.expr(1)}, Line: t.Line}
		p.expect("]")
	case t.Text == "{":
		left = &Expr{Kind: "LIST", Line: t.Line}
		for p.skipEnds(); p.peek().Text != "}"; p.skipEnds() {
			item := p.expr(1)
			if p.peek().Text == ":" {
				p.next()
				left.Text = "map"
				left.Args = append(left.Args, item, p.expr(1))
			} else {
				left.Args = append(left.Args, item)
			}
			p.skipEnds()
			if p.peek().Text != "," {
				break
			}
			p.next()
		}
		p.expect("}")
	case t.Kind == "STRING" || t.Kind == "CHAR" || t.Kind == "INT" || t.Kind == "FLOAT" || t.Kind == "IDENT":
		left = &Expr{Kind: t.Kind, Text: t.Text, Line: t.Line}
	case t.Text == "true" || t.Text == "false":
		left = &Expr{Kind: "BOOL", Text: t.Text, Line: t.Line}
	case t.Text == "!" || t.Text == "-" || t.Text == "~" || t.Text == "&" || t.Text == "*":
		left = &Expr{Kind: "UNARY", Text: t.Text, Args: []*Expr{p.expr(7)}, Line: t.Line}
	case t.Text == "(":
		left = p.expr(1)
		p.expect(")")
	default:
		fail(t.Line, "Wert erwartet, %q gefunden", t.Text)
	}
	for p.peek().Text == "." || p.peek().Text == "[" {
		if p.next().Text == "[" {
			left = &Expr{Kind: "AT", Args: []*Expr{left, p.expr(1)}, Line: t.Line}
			p.expect("]")
			continue
		}
		n := p.name()
		if p.peek().Text == "(" {
			p.next()
			left = &Expr{Kind: "METHOD", Text: n.Text, Args: append([]*Expr{left}, p.list(")")...), Line: n.Line}
		} else {
			left = &Expr{Kind: "FIELD", Text: n.Text, Args: []*Expr{left}, Line: n.Line}
		}
	}
	for {
		op := p.peek()
		prec := precedence[op.Text]
		if op.Kind != "OP" || prec < min {
			return left
		}
		p.next()
		p.skipEnds()
		left = &Expr{Kind: "BINARY", Text: op.Text, Args: []*Expr{left, p.expr(prec + 1)}, Line: op.Line}
	}
}

// list liest durch Komma getrennte Werte bis zum Ende-Zeichen.
func (p *parser) list(end string) []*Expr {
	var out []*Expr
	for p.skipEnds(); p.peek().Text != end; p.skipEnds() {
		out = append(out, p.expr(1))
		p.skipEnds()
		if p.peek().Text != "," {
			break
		}
		p.next()
	}
	p.expect(end)
	return out
}

// typ liest den Rest eines Typs: "*", "[]" oder "[Größe]".
func (p *parser) typ(base string) (string, *Expr) {
	for p.peek().Text == "*" {
		p.next()
		base += "*"
	}
	if p.peek().Text != "[" {
		return base, nil
	}
	p.next()
	var size *Expr
	if p.peek().Text != "]" {
		size = p.expr(1)
	}
	p.expect("]")
	for p.peek().Text == "[" {
		p.next()
		n := p.next()
		if n.Kind != "INT" || !isFloat(base) && base != "char" && base != "bool" && !isInt(base) && !p.sizedArray(base) {
			fail(n.Line, "innere Größen sind feste Zahlen, und nur für Zahlen, char und bool")
		}
		p.expect("]")
		base = p.inner(base, n.Text)
	}
	if isHandle(base) || isMap(base) || isFunc(base) {
		fail(p.peek().Line, "davon gibt es keine Arrays")
	}
	return base + "[]", size
}

func (p *parser) condition() *Expr {
	p.expect("(")
	e := p.expr(1)
	p.expect(")")
	return e
}

func (p *parser) block() []*Stmt {
	p.expect("{")
	var list []*Stmt
	for p.skipEnds(); p.peek().Text != "}"; p.skipEnds() {
		list = append(list, p.stmt())
		if end := p.peek(); end.Kind != "END" && end.Text != "}" {
			fail(end.Line, "Zeilenende erwartet, %q gefunden", end.Text)
		}
	}
	p.expect("}")
	return list
}

// simple liest Deklaration, Zuweisung oder Println.
func (p *parser) simple() *Stmt {
	t := p.next()
	s := &Stmt{Line: t.Line}
	if t.Text == "const" {
		s.Const, t = true, p.next()
		if !p.isType(t.Text) && t.Text != "map" {
			fail(t.Line, "nach const kommt ein Typ")
		}
	}
	switch {
	case p.isType(t.Text) || t.Text == "map":
		s.Kind = "DECL"
		if t.Text == "map" {
			s.Type = p.mapType()
		} else {
			s.Type, s.Size = p.typ(p.base(t))
		}
		name := p.next()
		if name.Kind != "IDENT" {
			fail(name.Line, "Name erwartet")
		}
		s.Name = name.Text
		if p.peek().Text == "," {
			return p.unpack(s)
		}
		if p.peek().Text == "=" {
			p.next()
			s.Value = p.expr(1)
		}
	case headers[t.Text] && p.peek().Text == ".":
		p.pos--
		s.Kind, s.Value = "CALL", p.expr(1)
	case t.Kind == "IDENT" && p.peek().Text == "(":
		p.pos--
		s.Kind, s.Value = "CALL", p.expr(1)
	case t.Kind == "IDENT" || t.Text == "*":
		s.Kind = "ASSIGN"
		if s.Deref = t.Text == "*"; !s.Deref {
			p.pos--
		}
		target := p.expr(8)
		if target.Kind == "METHOD" && !s.Deref {
			s.Kind, s.Value = "CALL", target
			return s
		}
		if target.Kind == "CALL" && !s.Deref {
			s.Kind, s.Value = "CALL", target
			return s
		}
		if target.Kind == "IDENT" && target.Text == "_" && p.peek().Text == "," {
			s.Name = "_"
			return p.unpack(s)
		}
		if p.peek().Text == "<-" {
			p.next()
			s.Kind, s.Value, s.Args = "SEND", p.expr(1), []*Expr{target}
			return s
		}
		lvalue(s, target)
		if p.peek().Text == "," {
			s.Op = "="
			return p.unpack(s)
		}
		op := p.next()
		s.Op = op.Text
		switch op.Text {
		case "++", "--":
		case "=", "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "<<=", ">>=":
			s.Value = p.expr(1)
			// a = append(a, x) wie in Go
			if v := s.Value; op.Text == "=" && v.Kind == "CALL" && v.Text == "append" && len(v.Args) > 0 && target.Kind == "IDENT" && v.Args[0].Text == target.Text {
				s.Kind = "CALL"
			}
		default:
			fail(op.Line, "Zuweisung erwartet, %q gefunden", op.Text)
		}
	default:
		fail(t.Line, "%q wird noch nicht unterstützt", t.Text)
	}
	return s
}

func (p *parser) stmt() *Stmt {
	t := p.peek()
	s := &Stmt{Line: t.Line}
	switch t.Text {
	case "select":
		p.next()
		p.selectStmt(s)
	case "go":
		p.next()
		call := p.simple()
		if call.Kind != "CALL" {
			fail(t.Line, "nach go steht ein Funktionsaufruf")
		}
		s.Kind, s.Value = "GO", call.Value
	case "<-": // Wert empfangen und wegwerfen
		s.Kind, s.Value = "CALL", p.expr(1)
	case "unsafe":
		p.next()
		s.Kind, s.Unsafe, s.Body = "BLOCK", true, p.block()
	case "defer":
		p.next()
		call := p.simple()
		if call.Kind != "CALL" {
			fail(t.Line, "nach defer kommt ein Aufruf")
		}
		s.Kind, s.Body = "DEFER", []*Stmt{call}
	case "switch":
		p.next()
		p.switchStmt(s)
	case "break", "continue":
		p.next()
		s.Kind = strings.ToUpper(t.Text)
	case "return":
		p.next()
		s.Kind = "RETURN"
		if k := p.peek(); k.Kind != "END" && k.Text != "}" {
			s.Value = p.expr(1)
			if p.peek().Text == "," {
				list := &Expr{Kind: "LIST", Args: []*Expr{s.Value}, Line: t.Line}
				for p.peek().Text == "," {
					p.next()
					list.Args = append(list.Args, p.expr(1))
				}
				s.Value = list
			}
		}
	case "{":
		s.Kind, s.Body = "BLOCK", p.block()
	case "if":
		p.next()
		s.Kind, s.Value, s.Body = "IF", p.condition(), p.block()
		mark := p.pos
		p.skipEnds()
		if p.peek().Text != "else" {
			p.pos = mark
			return s
		}
		p.next()
		if p.peek().Text == "if" {
			s.Else = []*Stmt{p.stmt()}
		} else {
			s.Else = p.block()
		}
	case "while":
		p.next()
		s.Kind, s.Value, s.Body = "LOOP", p.condition(), p.block()
	case "par":
		p.next()
		if p.peek().Text != "for" {
			fail(t.Line, "nach par kommt for")
		}
		loop := p.stmt()
		loop.Par = true
		return loop
	case "for":
		mark := p.pos
		p.next()
		s.Kind = "LOOP"
		p.expect("(")
		if p.isRange() {
			p.rangeLoop(s)
			return s
		}
		if p.peek().Text != ";" {
			s.Init = p.simple()
		}
		p.expect(";")
		if p.peek().Text != ";" {
			s.Value = p.expr(1)
		}
		p.expect(";")
		if p.peek().Text != ")" {
			s.Post = p.simple()
		}
		p.expect(")")
		if p.peek().Text == "reduce" {
			p.next()
			p.expect("(")
			p.expect("+")
			p.expect(":")
			s.Reduce = p.name().Text
			p.expect(")")
			if p.toks[mark-1].Text != "par" {
				fail(s.Line, "reduce geht nur mit par for")
			}
		}
		s.Body = p.block()
	default:
		return p.simple()
	}
	return s
}

func (p *parser) function() *Func {
	t := p.next()
	if t.Text != "void" && t.Text != "(" && (!p.isType(t.Text) || isHandle(t.Text) || t.Text == "func") {
		fail(t.Line, "Funktion erwartet, %q gefunden", t.Text)
	}
	var ret string
	var size *Expr
	if t.Text == "(" {
		ret = p.tuple()
	} else {
		ret, size = p.typ(p.base(t))
	}
	if size != nil {
		fail(t.Line, "als Rückgabe schreibt man %s[] ohne Größe", t.Text)
	}
	var recv *Param
	if p.peek().Text == "(" {
		p.next()
		k := p.next()
		if !p.types[p.resolve(k.Text)] {
			fail(k.Line, "Methoden gibt es nur für struct")
		}
		typ, size := p.typ(p.resolve(k.Text))
		if size != nil || strings.HasSuffix(typ, "]") {
			fail(k.Line, "Methoden gibt es nur für struct und struct*")
		}
		recv = &Param{Type: typ, Name: p.name().Text}
		p.expect(")")
	}
	name := p.next()
	if name.Kind != "IDENT" {
		fail(name.Line, "Funktionsname erwartet")
	}
	if p.generics[name.Text] != nil && p.peek().Text == "[" { // [T] ist schon bekannt
		for p.next().Text != "]" {
		}
	}
	f := &Func{Ret: ret, Name: name.Text, Line: t.Line}
	if recv != nil {
		f.Name = strings.TrimSuffix(recv.Type, "*") + "." + f.Name
		f.Params = append(f.Params, *recv)
	}
	p.expect("(")
	for p.skipEnds(); p.peek().Text != ")"; p.skipEnds() {
		var a Param
		k := p.next()
		if k.Text == "const" {
			a.Const, k = true, p.next()
		}
		if !p.isType(k.Text) && k.Text != "map" {
			fail(k.Line, "Typ erwartet, %q gefunden", k.Text)
		}
		var size *Expr
		if k.Text == "map" {
			a.Type = p.mapType()
		} else {
			a.Type, size = p.typ(p.base(k))
		}
		n := p.next()
		if n.Kind != "IDENT" || size != nil {
			fail(n.Line, "Parameter falsch geschrieben")
		}
		a.Name = n.Text
		f.Params = append(f.Params, a)
		if p.peek().Text != "," {
			break
		}
		p.next()
	}
	p.expect(")")
	f.Body = p.block()
	return f
}

// Parse liest: package, import "fmt" und beliebig viele Funktionen.
func Parse(toks []Token) (prog *Program, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = r.(error)
		}
	}()
	p := &parser{toks: toks, imports: map[string]bool{}, types: map[string]bool{}, alias: map[string]string{}, tuples: map[string]string{}, generics: map[string]*generic{}, done: map[string]bool{}}
	p.scanTypes()
	p.scanGenerics()
	prog = &Program{}
	p.prog = prog
	p.expect("package")
	p.expect("main")
	p.skipEnds()
	for p.skipEnds(); p.peek().Text == "import"; p.skipEnds() {
		p.next()
		t := p.next()
		if !headers[strings.Trim(t.Text, `"`)] {
			fail(t.Line, "die Bibliothek %s gibt es nicht", t.Text)
		}
		p.imports[strings.Trim(t.Text, `"`)] = true
	}
	for p.skipEnds(); p.peek().Kind != "EOF"; p.skipEnds() {
		if end := p.genericAt(p.pos); end > 0 { // erst beim Aufruf übersetzt
			p.pos = end
			continue
		}
		switch p.peek().Text {
		case "struct", "enum", "typedef":
			p.typeDecl(prog)
		default:
			if p.global() {
				prog.Globals = append(prog.Globals, p.simple())
				continue
			}
			prog.Funcs = append(prog.Funcs, p.function())
		}
	}
	return prog, nil
}

func (p *parser) sizedArray(t string) bool { _, _, ok := fixed(t); return ok }

// inner: bei float[3][4][5] gehört die letzte Größe ganz nach innen.
func (p *parser) inner(base, n string) string {
	if i := strings.IndexByte(base, '['); i >= 0 {
		return base[:i] + "[" + n + "]" + base[i:]
	}
	return base + "[" + n + "]"
}

func (p *parser) need(t Token) {
	if !p.imports[t.Text] {
		fail(t.Line, `import "%s" fehlt`, t.Text)
	}
}
