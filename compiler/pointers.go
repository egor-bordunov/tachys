// Zeiger, Methoden, feste Arrays in structs und Arrays als Rückgabewert.
//
// Wichtig fürs Tempo: Zeiger können nie in ein Array aus einfachen Werten
// zeigen. Deshalb darf der Compiler diese Arrays weiter als "noalias" markieren.
package compiler

import (
	"fmt"
	"strconv"
	"strings"
)

// Step ist ein Schritt hinter dem Namen: .feld oder [index].
type Step struct {
	Field string
	Index *Expr
}

func isPointer(t string) bool { return strings.HasSuffix(t, "*") }

// fixed zerlegt "int[4]" in "int" und 4.
func fixed(t string) (string, int, bool) {
	i := strings.LastIndexByte(t, '[')
	if i < 0 || !strings.HasSuffix(t, "]") {
		return "", 0, false
	}
	n, err := strconv.Atoi(t[i+1 : len(t)-1])
	return t[:i], n, err == nil
}

// lvalue zerlegt das Ziel einer Zuweisung in Name, Index und weitere Schritte.
func lvalue(s *Stmt, e *Expr) {
	switch e.Kind {
	case "IDENT":
		s.Name = e.Text
	case "INDEX":
		s.Name, s.Index = e.Text, e.Args[0]
	case "FIELD":
		lvalue(s, e.Args[0])
		s.Path = append(s.Path, Step{Field: e.Text})
	case "AT":
		lvalue(s, e.Args[0])
		s.Path = append(s.Path, Step{Index: e.Args[1]})
	default:
		fail(e.Line, "hier kann man nichts zuweisen")
	}
}

// register legt den LLVM-Typ für T*, T[n] und T[] an.
func (g *gen) register(t string, line int) {
	if _, ok := llType[t]; ok {
		return
	}
	if isMap(t) {
		g.registerMap(t, line)
		return
	}
	if isChan(t) {
		g.registerChan(t, line)
		return
	}
	if isFunc(t) {
		g.registerFunc(t, line)
		return
	}
	base := strings.TrimSuffix(strings.TrimSuffix(t, "*"), "[]")
	elem, n, isFixed := fixed(t)
	if isFixed {
		base = elem
	}
	g.register(base, line)
	if base == "file" || base == "void" || strings.HasSuffix(base, "[]") {
		fail(line, "den Typ %s gibt es nicht", t)
	}
	switch {
	case isPointer(t):
		llType[t] = "ptr"
	case isFixed:
		if n < 1 {
			fail(line, "ein Array braucht mindestens einen Platz")
		}
		llType[t] = "[" + strconv.Itoa(n) + " x " + llType[base] + "]"
	case strings.HasSuffix(t, "[]"):
		llType[t] = "{ ptr, i32 }"
	default:
		fail(line, "den Typ %s gibt es nicht", t)
	}
}

func (g *gen) registerAll(funcs []*Func) {
	for _, f := range funcs {
		g.register(f.Ret, f.Line)
		for _, p := range f.Params {
			if p.Type != "file" {
				g.register(p.Type, f.Line)
			}
		}
		walk(f.Body, func(s *Stmt) {
			if s.Kind == "DECL" && s.Type != "" && s.Type != "file" {
				g.register(s.Type, s.Line)
			}
		}, func(e *Expr) {
			if e.Kind == "NEW" {
				g.register(e.Text+"*", e.Line)
			}
		})
	}
}

// root ist die Variable, in der ein Ausdruck liegt (leer bei Zeigerzielen).
func root(e *Expr) string {
	switch e.Kind {
	case "IDENT", "INDEX":
		return e.Text
	case "FIELD", "AT":
		return root(e.Args[0])
	}
	return ""
}

func addressable(e *Expr) bool {
	switch e.Kind {
	case "IDENT", "INDEX", "FIELD", "AT":
		return true
	}
	return e.Kind == "UNARY" && e.Text == "*"
}

// addr liefert Typ und Adresse eines Ausdrucks. Werte ohne Adresse
// (z. B. Funktionsergebnisse) werden kurz auf den Stack gelegt.
func (g *gen) addr(e *Expr) (string, string) {
	switch {
	case e.Kind == "IDENT" && g.declared(e.Text):
		if v := g.lookup(e.Text, e.Line); v.size == "" && !isRef(v.typ) {
			return v.typ, v.ptr
		}
		fail(e.Line, "%s hat hier keine nutzbare Adresse", e.Text)
	case e.Kind == "INDEX":
		if v := g.lookup(e.Text, e.Line); v.size != "" {
			return g.element(e.Text, e.Args[0], e.Line)
		} else if _, _, ok := fixed(v.typ); ok || isPointer(v.typ) {
			return g.at(v.typ, v.ptr, e.Args[0], e.Line)
		}
	case e.Kind == "FIELD":
		t, p := g.addr(e.Args[0])
		return g.member(t, p, e.Text, e.Line)
	case e.Kind == "AT":
		t, p := g.addr(e.Args[0])
		return g.at(t, p, e.Args[1], e.Line)
	case e.Kind == "UNARY" && e.Text == "*":
		t, v := g.value(e.Args[0])
		if !isPointer(t) {
			fail(e.Line, "* geht nur mit einem Zeiger, nicht mit %s", t)
		}
		return strings.TrimSuffix(t, "*"), g.notNull(v, e.Line)
	}
	t, v := g.value(e)
	p := g.alloca(t)
	g.emit("store %s %s, ptr %s", llType[t], v, p)
	return t, p
}

// member geht zu einem Feld; Zeiger werden dabei von selbst verfolgt.
func (g *gen) member(t, p, name string, line int) (string, string) {
	if isPointer(t) {
		t, p = strings.TrimSuffix(t, "*"), g.notNull(g.op("load ptr, ptr %s", p), line)
	}
	i, ft := g.field(t, name, line)
	return ft, g.op("getelementptr inbounds %s, ptr %s, i32 0, i32 %d", llType[t], p, i)
}

func (g *gen) at(t, p string, index *Expr, line int) (string, string) {
	if isPointer(t) { // p[i] wie in C, ohne Grenzprüfung
		if g.unsafe == 0 {
			fail(line, "p[i] ist nicht speichersicher und geht nur in unsafe { }")
		}
		it, i := g.value(index)
		if !isInt(it) {
			fail(line, "Index muss int sein")
		}
		elem := strings.TrimSuffix(t, "*")
		base := g.notNull(g.op("load ptr, ptr %s", p), line)
		return elem, g.op("getelementptr %s, ptr %s, %s %s", llType[elem], base, llType[it], i)
	}
	elem, n, ok := fixed(t)
	if !ok {
		fail(line, "%s kann man nicht mit [ ] benutzen", t)
	}
	it, i := g.value(index)
	if !isInt(it) {
		fail(line, "Index muss int sein")
	}
	wide := i
	if intBits[it] != 64 {
		wide = g.extend(it, i, "i64")
	}
	g.check(wide, fmt.Sprint(n), line)
	return elem, g.op("getelementptr inbounds %s, ptr %s, i32 0, i64 %s", llType[t], p, wide)
}

// load liest einen Wert an einer Adresse.
func (g *gen) load(t, p string) (string, string) {
	return t, g.op("load %s, ptr %s", llType[t], p)
}

// index ist name[i] oder ausdruck[i] beim Lesen.
func (g *gen) index(e *Expr) (string, string) {
	var t, p string
	if e.Kind == "AT" {
		t, p = g.addr(e.Args[0])
	} else {
		v := g.lookup(e.Text, e.Line)
		if isMap(v.typ) {
			return g.mapGet(v, g.keyPtr(v, e.Args[0]))
		}
		if v.bits {
			return g.readBit(v, e.Args[0], e.Line)
		}
		if v.size != "" {
			return g.load(g.element(e.Text, e.Args[0], e.Line))
		}
		t, p = v.typ, v.ptr
	}
	i := e.Args[len(e.Args)-1]
	if t == "string" {
		s := g.op("load ptr, ptr %s", p)
		it, n := g.value(i)
		if !isInt(it) {
			fail(e.Line, "Index muss int sein")
		}
		wide := n
		if intBits[it] != 64 {
			wide = g.extend(it, n, "i64")
		}
		if !unchecked {
			g.guard(g.op("icmp ult i64 %s, %s", wide, g.op("call i64 @strlen(ptr %s)", s)), "Index außerhalb des Strings", e.Line)
		}
		return "char", g.op("load i8, ptr %s", g.op("getelementptr i8, ptr %s, i64 %s", s, wide))
	}
	return g.load(g.at(t, p, i, e.Line))
}

// address ist der Operator &.
func (g *gen) address(e *Expr) (string, string) {
	if !addressable(e) {
		fail(e.Line, "& braucht eine Variable")
	}
	if name := root(e); name != "" && g.lookup(name, e.Line).constant {
		fail(e.Line, "%s ist const", name)
	}
	t, p := g.addr(e)
	if e.Kind == "INDEX" && g.lookup(e.Text, e.Line).size != "" && g.structs[t] == nil {
		fail(e.Line, "in Arrays aus einfachen Werten darf kein Zeiger zeigen")
	}
	g.register(t+"*", e.Line)
	return t + "*", p
}

func (g *gen) allocate(e *Expr) (string, string) {
	t := e.Text
	g.register(t+"*", e.Line)
	p := g.op("call ptr @tachys_calloc(i64 1, i64 ptrtoint (ptr getelementptr (%s, ptr null, i32 1) to i64))", llType[t])
	g.emit("store %s %s, ptr %s", llType[t], g.zero(t), p)
	return t + "*", p
}

// receiver übergibt das Objekt vor dem Punkt an eine Methode.
func (g *gen) receiver(e *Expr, want Param, t, p string) string {
	obj := e.Args[0]
	if isPointer(t) {
		t, p = strings.TrimSuffix(t, "*"), g.notNull(g.op("load ptr, ptr %s", p), e.Line)
	} else if isPointer(want.Type) {
		if !addressable(obj) {
			fail(e.Line, "%s ändert sein Objekt und braucht eine Variable", e.Text)
		}
		if name := root(obj); name != "" && g.lookup(name, e.Line).constant && !want.Const {
			fail(e.Line, "%s ist const", name)
		}
	}
	if isPointer(want.Type) {
		return "ptr " + p
	}
	return llType[t] + " " + g.op("load %s, ptr %s", llType[t], p)
}

// returnArray gibt ein Array an den Aufrufer weiter, der es dann freigibt.
func (g *gen) returnArray(s *Stmt) {
	want := g.current.Ret
	var ptr, size, moved string
	switch e := s.Value; {
	case e == nil:
		fail(s.Line, "return braucht ein %s", want)
	case e.Kind == "LIST":
		v := g.declareArray(&Stmt{Type: want, Value: e, Line: s.Line})
		ptr, size, moved = v.ptr, v.size, v.ptr
	case e.Kind == "IDENT":
		v := g.array(e.Text, e.Line)
		if v.typ != want {
			fail(s.Line, "return liefert %s, erwartet wird %s", v.typ, want)
		}
		ptr, size = v.ptr, v.size
		for _, scope := range g.owned {
			for _, o := range scope {
				if o == "call void @tachys_free(ptr "+ptr+")" {
					moved = ptr // eigenes Array: ohne Kopie weitergeben
				}
			}
		}
		if moved == "" {
			ptr = g.copyArray(want, v)
		}
	default:
		t, v := g.value(e)
		if t != want {
			fail(s.Line, "return liefert %s, erwartet wird %s", t, want)
		}
		ptr = g.op("extractvalue { ptr, i32 } %s, 0", v)
		size = g.op("extractvalue { ptr, i32 } %s, 1", v)
	}
	for i := len(g.owned) - 1; i >= 0; i-- {
		for k := len(g.owned[i]) - 1; k >= 0; k-- {
			if o := g.owned[i][k]; moved == "" || o != "call void @tachys_free(ptr "+moved+")" {
				g.release(o)
			}
		}
	}
	pair := g.op("insertvalue { ptr, i32 } undef, ptr %s, 0", ptr)
	g.emit("ret { ptr, i32 } %s", g.op("insertvalue { ptr, i32 } %s, i32 %s, 1", pair, size))
	g.label(g.name("after"))
}

func (g *gen) copyArray(t string, v variable) string {
	elem := llType[strings.TrimSuffix(t, "[]")]
	wide := g.op("sext i32 %s to i64", v.size)
	one := "ptrtoint (ptr getelementptr (" + elem + ", ptr null, i32 1) to i64)"
	p := g.op("call ptr @%s(i64 %s, i64 %s)", allocator(elem), wide, one)
	g.op("call ptr @memcpy(ptr %s, ptr %s, i64 %s)", p, v.ptr, g.op("mul i64 %s, %s", wide, one))
	return p
}
