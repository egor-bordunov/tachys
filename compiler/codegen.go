// Codegenerator: prüft die Typen und erzeugt LLVM-IR als Text.
package compiler

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

var llType = map[string]string{"int": "i32", "float": "float", "bool": "i1", "string": "ptr", "void": "void", "char": "i8", "int:8": "i8", "int:16": "i16", "int:64": "i64", "uint": "i32", "uint:8": "i8", "uint:16": "i16", "uint:64": "i64", "float:64": "double", "map": "ptr", "file": "ptr", "builder": "ptr", "reader": "ptr"}

// Bei Arrays ist ptr der erste Eintrag und size die Länge.
type variable struct {
	typ, ptr, size string
	data, count    string // Arrays, die mit append wachsen
	room           string
	bits           bool // bool-Array als Bitfeld, siehe bitset.go
	constant       bool
}

type loop struct {
	brk, cont string
	depth     int
	cdepth    int // Tiefe, ab der continue aufräumt
}

type gen struct {
	loops                  []loop
	globals, allocas, code strings.Builder
	extra                  strings.Builder
	scopes                 []map[string]variable
	n                      int
	funcs                  map[string]*Func
	growing                map[string]bool
	escaping               map[string]bool
	bitsets                map[string]bool
	building               map[string]string // String -> Builder während einer Schleife
	hasDefer               bool
	unsafe                 int
	deferred               []deferred
	global                 map[string]variable
	changesGlobals         map[string]bool
	usesChannels           map[string]bool
	racy                   map[string]string
	structs                map[string]*StructDef
	enums                  map[string]bool
	values                 map[string]enumValue
	first                  map[string]int
	current                *Func
	owned                  [][]string // je Bereich die freizugebenden Arrays
}

// name liefert einen neuen, eindeutigen Namen.
func (g *gen) name(prefix string) string {
	g.n++
	return fmt.Sprintf("%s%d", prefix, g.n)
}

func (g *gen) emit(format string, args ...any) {
	fmt.Fprintf(&g.code, "  "+format+"\n", args...)
}

// op schreibt eine Anweisung mit Ergebnis und liefert dessen Register.
func (g *gen) op(format string, args ...any) string {
	reg := g.name("%r")
	g.emit("%s = "+format, append([]any{reg}, args...)...)
	return reg
}

func (g *gen) label(l string) { fmt.Fprintf(&g.code, "%s:\n", l) }

// Alle allocas stehen am Anfang, sonst wächst der Stack in Schleifen.
func (g *gen) alloca(t string) string {
	p := g.name("%v")
	fmt.Fprintf(&g.allocas, "  %s = alloca %s\n", p, llType[t])
	return p
}

func (g *gen) text(s string) string {
	name := g.name("@.s")
	var b strings.Builder
	for _, c := range []byte(s) {
		if c >= 32 && c < 127 && c != '"' && c != '\\' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "\\%02X", c)
		}
	}
	fmt.Fprintf(&g.globals, "%s = private constant [%d x i8] c\"%s\\00\"\n", name, len(s)+1, b.String())
	return name
}

func unquote(e *Expr) string {
	s, err := strconv.Unquote(e.Text)
	if err != nil {
		fail(e.Line, "ungültiger Text %s", e.Text)
	}
	return s
}

func (g *gen) lookup(name string, line int) variable {
	for i := len(g.scopes) - 1; i >= 0; i-- {
		if v, ok := g.scopes[i][name]; ok {
			if v.data != "" { // Adresse und Länge können sich geändert haben
				v.ptr, v.size = g.op("load ptr, ptr %s", v.data), g.op("load i32, ptr %s", v.count)
				v.data = ""
			}
			return v
		}
	}
	fail(line, "%s ist nicht deklariert", name)
	return variable{}
}

// contract erlaubt FMA, genau wie clang es bei C macht.
var floatOps = map[string]string{
	"+": "fadd contract", "-": "fsub contract", "*": "fmul contract", "/": "fdiv",
	"==": "fcmp oeq", "!=": "fcmp une",
	"<": "fcmp olt", "<=": "fcmp ole", ">": "fcmp ogt", ">=": "fcmp oge",
}

var intOps = map[string]string{
	"+": "add", "-": "sub", "*": "mul", "/": "sdiv", "%": "srem",
	"&": "and", "|": "or", "^": "xor", "<<": "shl", ">>": "ashr",
	"<": "icmp slt", "<=": "icmp sle", ">": "icmp sgt", ">=": "icmp sge",
}

func (g *gen) binary(op, t, a, b string, line int) (string, string) {
	if isFloat(t) {
		code, ok := floatOps[op]
		if !ok {
			fail(line, "%s geht nicht mit float", op)
		}
		result := t
		if strings.HasPrefix(code, "fcmp") {
			result = "bool"
		}
		return result, g.op("%s %s %s, %s", code, llType[t], a, b)
	}
	if t == "string" {
		switch op {
		case "+":
			return "string", g.op("call ptr @str_concat(ptr %s, ptr %s)", a, b)
		case "==", "!=":
			cmp := map[string]string{"==": "eq", "!=": "ne"}[op]
			return "bool", g.op("icmp %s i32 %s, 0", cmp, g.op("call i32 @strcmp(ptr %s, ptr %s)", a, b))
		}
		fail(line, "%s geht nicht mit string", op)
	}
	if g.structs[t] != nil || strings.HasSuffix(t, "]") {
		fail(line, "%s geht nicht mit einem struct, vergleiche die Felder", op)
	}
	if op == "==" || op == "!=" {
		cmp := map[string]string{"==": "eq", "!=": "ne"}[op]
		return "bool", g.op("icmp %s %s %s, %s", cmp, llType[t], a, b)
	}
	code := intOps[op]
	if t == "char" && strings.HasPrefix(code, "icmp") {
		code = strings.Replace(code, " s", " u", 1)
	} else if isUint(t) {
		code = unsigned(code)
	} else if !isInt(t) {
		fail(line, "%s geht nur mit int, nicht mit %s", op, t)
	}
	if (op == "/" || op == "%") && b == "0" {
		fail(line, "Division durch 0")
	}
	if op == "/" || op == "%" {
		b = g.divisor(t, a, b, line)
	}
	if op == "<<" || op == ">>" { // zu große Verschiebungen wären undefiniert
		b = g.op("and %s %s, %d", llType[t], b, intBits[t]-1)
	}
	result := t
	if strings.HasPrefix(code, "icmp") {
		result = "bool"
	}
	return result, g.op("%s %s %s, %s", code, llType[t], a, b)
}

func doubleConstant(f float64) string { return fmt.Sprintf("0x%016X", math.Float64bits(f)) }

func floatConstant(f float64) string {
	return fmt.Sprintf("0x%016X", math.Float64bits(float64(float32(f))))
}

// value liefert Typ und LLVM-Wert eines Ausdrucks.
func (g *gen) value(e *Expr) (string, string) {
	switch e.Kind {
	case "STRING":
		return "string", g.text(unquote(e))
	case "BIG":
		return e.Args[0].Text, e.Text
	case "BOOL":
		return "bool", e.Text
	case "CHAR":
		r, _, rest, err := strconv.UnquoteChar(e.Text[1:len(e.Text)-1], '\'')
		if err != nil || rest != "" || r > 255 {
			fail(e.Line, "%s ist kein einzelnes Byte", e.Text)
		}
		return "char", strconv.Itoa(int(r))
	case "INT":
		v, err := strconv.ParseInt(e.Text, 10, 32)
		if err != nil {
			fail(e.Line, "%s passt nicht in int", e.Text)
		}
		return "int", strconv.FormatInt(v, 10)
	case "FLOAT":
		f, err := strconv.ParseFloat(e.Text, 32)
		if err != nil {
			fail(e.Line, "%s passt nicht in float", e.Text)
		}
		return "float", floatConstant(f)
	case "NULL":
		return "null", "null"
	case "MAKECHAN":
		return g.makeChan(e)
	case "RECV":
		return g.receive(e)
	case "MALLOC":
		return g.malloc(e)
	case "SIZEOF":
		g.register(e.Text, e.Line)
		return "int", g.op("trunc i64 %s to i32", sizeOf(llType[e.Text]))
	case "NEW":
		return g.allocate(e)
	case "CALL", "METHOD":
		t, v := g.call(e)
		if t == "void" {
			fail(e.Line, "%s liefert keinen Wert", e.Text)
		}
		return t, v
	case "INDEX", "AT":
		return g.index(e)
	case "LIST":
		fail(e.Line, "{...} geht nur, wo ein Array oder struct erwartet wird")
	case "FIELD":
		return g.load(g.addr(e))
	case "IDENT":
		if c, ok := g.values[e.Text]; ok && !g.declared(e.Text) {
			return c.typ, strconv.Itoa(c.n)
		}
		if f := g.funcs[e.Text]; f != nil && !g.declared(e.Text) && f.Name != "main" {
			t := funcType(f)
			g.register(t, e.Line)
			return t, "@tc_" + f.Name
		}
		v := g.lookup(e.Text, e.Line)
		if isRef(v.typ) {
			fail(e.Line, "%s kann man so nicht benutzen", e.Text)
		}
		if v.size != "" {
			fail(e.Line, "%s ist ein Array", e.Text)
		}
		return v.typ, g.op("load %s, ptr %s", llType[v.typ], v.ptr)
	case "UNARY":
		if e.Text == "&" {
			return g.address(e.Args[0])
		}
		if e.Text == "*" {
			return g.load(g.addr(e))
		}
		t, a := g.value(e.Args[0])
		if e.Text == "!" && t == "bool" {
			return t, g.op("xor i1 %s, true", a)
		}
		if e.Text == "-" && isInt(t) {
			return t, g.op("sub %s 0, %s", llType[t], a)
		}
		if e.Text == "~" && isInt(t) {
			return t, g.op("xor %s %s, -1", llType[t], a)
		}
		if e.Text == "-" && isFloat(t) {
			return t, g.op("fneg %s %s", llType[t], a)
		}
		fail(e.Line, "%s geht nicht mit %s", e.Text, t)
	}
	if e.Text == "&&" || e.Text == "||" {
		return "bool", g.logic(e)
	}
	// Eine Zahl wie 5 passt sich der Größe der anderen Seite an.
	var ta, a, tb, b string
	if (isLiteral(e.Args[0]) || e.Args[0].Kind == "NULL") && !isLiteral(e.Args[1]) {
		tb, b = g.value(e.Args[1])
		ta, a = g.typed(e.Args[0], tb)
	} else {
		ta, a = g.value(e.Args[0])
		tb, b = g.typed(e.Args[1], ta)
	}
	if ta != tb {
		fail(e.Line, "%s zwischen %s und %s", e.Text, ta, tb)
	}
	return g.binary(e.Text, ta, a, b, e.Line)
}

func (g *gen) declared(name string) bool {
	for _, s := range g.scopes {
		if _, ok := s[name]; ok {
			return true
		}
	}
	return false
}

func (g *gen) array(name string, line int) variable {
	v := g.lookup(name, line)
	if v.size == "" {
		fail(line, "%s ist kein Array", name)
	}
	return v
}

// element liefert Typ und Adresse von name[index]. Ohne Grenzprüfung, wie in C.
func (g *gen) element(name string, index *Expr, line int) (string, string) {
	v := g.array(name, line)
	t, i := g.value(index)
	if !isInt(t) {
		fail(line, "Index muss int sein")
	}
	wide := i
	if intBits[t] != 64 {
		wide = g.extend(t, i, "i64")
	}
	g.check(wide, v.size, line)
	elem := strings.TrimSuffix(v.typ, "[]")
	return elem, g.op("getelementptr inbounds %s, ptr %s, i64 %s", llType[elem], v.ptr, wide)
}

// Zahlen enthalten keine Zeiger, der Collector muss sie nicht durchsuchen.
func allocator(llvm string) string {
	switch llvm {
	case "i1", "i8", "i16", "i32", "i64", "float", "double":
		return "tachys_calloc_atomic"
	}
	return "tachys_calloc"
}

func isHandle(t string) bool { return t == "file" || t == "builder" || t == "reader" }

// isRef: wird als Referenz weitergegeben.
func isRef(t string) bool { return isMap(t) || isHandle(t) }

func (g *gen) key(e *Expr) string {
	t, v := g.value(e)
	if t != "string" {
		fail(e.Line, "der Schlüssel muss ein string sein")
	}
	return v
}

func (g *gen) mapArg(e *Expr) variable {
	v := g.lookup(e.Text, e.Line)
	if e.Kind != "IDENT" || !isMap(v.typ) {
		fail(e.Line, "%s ist keine map", e.Text)
	}
	return v
}

func (g *gen) call(e *Expr) (string, string) {
	if e.Kind == "METHOD" {
		return g.invoke(e)
	}
	if g.declared(e.Text) {
		if v := g.lookup(e.Text, e.Line); isFunc(v.typ) {
			return g.funcCall(e, v)
		}
	}
	if strings.Contains(e.Text, ".") && g.funcs[e.Text] == nil {
		return g.libraryCall(e)
	}
	if isFloat(e.Text) || e.Text == "char" || e.Text == "string" || isInt(e.Text) {
		return g.convert(e)
	}
	switch e.Text {
	case "free":
		if len(e.Args) != 1 {
			fail(e.Line, "free braucht einen Zeiger")
		}
		t, v := g.value(e.Args[0])
		if !isPointer(t) {
			fail(e.Line, "free geht nur mit Zeigern aus new, Arrays werden von selbst freigegeben")
		}
		g.emit("call void @tachys_free(ptr %s)", v)
		return "void", ""
	case "append":
		if g.funcs[e.Text] == nil {
			return g.appendCall(e)
		}
	case "realloc":
		if g.funcs[e.Text] == nil {
			return g.reallocCall(e)
		}
	case "copy", "fill":
		if g.funcs[e.Text] == nil {
			return g.memory(e)
		}
	case "panic":
		if g.funcs["panic"] == nil {
			if len(e.Args) != 1 {
				fail(e.Line, "panic braucht einen Text")
			}
			t, v := g.value(e.Args[0])
			if t != "string" {
				fail(e.Line, "panic braucht einen Text")
			}
			g.emit("call void @tachys_panic(ptr %s)", v)
			return "void", ""
		}
	case "keys":
		if g.funcs["keys"] == nil {
			if len(e.Args) != 1 {
				fail(e.Line, "keys braucht eine map")
			}
			m := g.mapArg(e.Args[0])
			k, _ := mapTypes(m.typ)
			g.register(k+"[]", e.Line)
			n := g.alloca("int")
			data := g.op("call ptr @map_keys(ptr %s, ptr %s)", m.ptr, n)
			pair := g.op("insertvalue { ptr, i32 } undef, ptr %s, 0", data)
			return k + "[]", g.op("insertvalue { ptr, i32 } %s, i32 %s, 1", pair, g.op("load i32, ptr %s", n))
		}
	case "delete":
		if len(e.Args) != 2 {
			fail(e.Line, "delete braucht eine map und einen Schlüssel")
		}
		m := g.mapArg(e.Args[0])
		if m.constant {
			fail(e.Line, "%s ist const", e.Args[0].Text)
		}
		g.emit("call void @map_delete(ptr %s, ptr %s)", m.ptr, g.keyPtr(m, e.Args[1]))
		return "void", ""
	case "close", "cap":
		if g.funcs[e.Text] == nil {
			if len(e.Args) != 1 {
				fail(e.Line, "%s braucht einen Channel", e.Text)
			}
			_, c := g.channel(e.Args[0])
			if e.Text == "cap" {
				return "int", g.op("call i32 @chan_cap(ptr %s)", c)
			}
			g.emit("call void @chan_close(ptr %s)", c)
			return "void", ""
		}
	case "has":
		if len(e.Args) != 2 {
			fail(e.Line, "has braucht eine map und einen Schlüssel")
		}
		m := g.mapArg(e.Args[0])
		found := g.op("call i32 @map_has(ptr %s, ptr %s)", m.ptr, g.keyPtr(m, e.Args[1]))
		return "bool", g.op("icmp ne i32 %s, 0", found)
	case "len":
		if len(e.Args) != 1 {
			fail(e.Line, "%s braucht genau einen Wert", e.Text)
		}
		a := e.Args[0]
		if a.Kind == "IDENT" {
			if v := g.lookup(a.Text, a.Line); isChan(v.typ) {
				return "int", g.op("call i32 @chan_len(ptr %s)", g.op("load ptr, ptr %s", v.ptr))
			}
			if v := g.lookup(a.Text, a.Line); isMap(v.typ) {
				return "int", g.op("call i32 @map_len(ptr %s)", v.ptr)
			} else if v.size != "" {
				return "int", v.size
			}
		}
		t, v := g.value(a)
		if _, n, ok := fixed(t); ok {
			return "int", strconv.Itoa(n)
		}
		if t != "string" {
			fail(e.Line, "len geht nicht mit %s", t)
		}
		return "int", g.op("trunc i64 %s to i32", g.op("call i64 @strlen(ptr %s)", v))
	}
	return g.invoke(e)
}

func (g *gen) invoke(e *Expr) (string, string) {
	var objType, obj string
	name := e.Text
	if e.Kind == "METHOD" {
		objType, obj = g.addr(e.Args[0])
		name = strings.TrimSuffix(objType, "*") + "." + e.Text
	}
	f, ok := g.funcs[name]
	if !ok || name == "main" {
		fail(e.Line, "Funktion %s gibt es nicht", name)
	}
	if len(e.Args) != len(f.Params) {
		fail(e.Line, "%s braucht %d Werte", f.Name, len(f.Params))
	}
	var args []string
	arrays := map[string]bool{} // Name -> wird verändert
	for i, p := range f.Params {
		a := e.Args[i]
		if i == 0 && e.Kind == "METHOD" {
			args = append(args, g.receiver(e, p, objType, obj))
			continue
		}
		if strings.HasSuffix(p.Type, "[]") {
			if a.Kind != "IDENT" {
				fail(e.Line, "%s erwartet ein Array", p.Name)
			}
			v := g.array(a.Text, e.Line)
			if v.typ != p.Type {
				fail(e.Line, "%s erwartet %s", p.Name, p.Type)
			}
			if v.constant && !p.Const {
				fail(e.Line, "%s ist const", a.Text)
			}
			if written, seen := arrays[a.Text]; seen && (written || !p.Const) {
				fail(e.Line, "%s darf sich nicht überlappen", a.Text)
			}
			arrays[a.Text] = arrays[a.Text] || !p.Const
			args = append(args, "ptr "+v.ptr, "i32 "+v.size)
			continue
		}
		if isRef(p.Type) {
			m := g.lookup(a.Text, e.Line)
			if a.Kind != "IDENT" || m.typ != p.Type {
				fail(e.Line, "%s erwartet %s", p.Name, p.Type)
			}
			if m.constant && !p.Const {
				fail(e.Line, "%s ist const", a.Text)
			}
			args = append(args, "ptr "+m.ptr)
			continue
		}
		t, v := g.typed(a, p.Type)
		if t != p.Type {
			fail(e.Line, "%s erwartet %s, nicht %s", p.Name, p.Type, t)
		}
		args = append(args, llType[t]+" "+v)
	}
	code := fmt.Sprintf("call %s @tc_%s(%s)", llType[f.Ret], f.Name, strings.Join(args, ", "))
	if f.Ret == "void" {
		g.emit("%s", code)
		return "void", ""
	}
	return f.Ret, g.op("%s", code)
}

// free gibt die Arrays aller Bereiche ab der Tiefe from frei.
func (g *gen) free(from int) {
	for i := len(g.owned) - 1; i >= from; i-- {
		for k := len(g.owned[i]) - 1; k >= 0; k-- {
			g.release(g.owned[i][k])
		}
	}
}

// own merkt sich, was am Ende des Bereichs freigegeben werden muss.
func (g *gen) own(format, ptr string) {
	g.owned[len(g.owned)-1] = append(g.owned[len(g.owned)-1], fmt.Sprintf(format, ptr))
}

func (g *gen) declareArray(s *Stmt) variable {
	elem := strings.TrimSuffix(s.Type, "[]")
	var values []*Expr
	var size string
	if v := s.Value; s.Size == nil && v != nil && (v.Kind == "CALL" || v.Kind == "METHOD" || v.Kind == "RECV") {
		t, r := g.value(v)
		if t != s.Type {
			fail(s.Line, "%s ist %s, der Wert ist %s", s.Name, s.Type, t)
		}
		p := g.op("extractvalue { ptr, i32 } %s, 0", r)
		n := g.op("extractvalue { ptr, i32 } %s, 1", r)
		g.own("call void @tachys_free(ptr %s)", p)
		return variable{typ: s.Type, ptr: p, size: n, constant: s.Const}
	}
	switch {
	case s.Size != nil && s.Value == nil:
		t, v := g.value(s.Size)
		if t != "int" {
			fail(s.Line, "die Größe muss int sein")
		}
		size = v
	case s.Size == nil && s.Value != nil && s.Value.Kind == "LIST":
		values = s.Value.Args
		size = strconv.Itoa(len(values))
	default:
		fail(s.Line, "Array braucht entweder [Größe] oder = {...}")
	}
	wide := g.op("sext i32 %s to i64", size)
	size64 := fmt.Sprintf("ptrtoint (ptr getelementptr (%s, ptr null, i32 1) to i64)", llType[elem])
	p := g.op("call ptr @%s(i64 %s, i64 %s)", allocator(llType[elem]), wide, size64)
	if (g.structs[elem] != nil || elem == "string" || g.first[elem] != 0) && values == nil {
		g.fill(p, size, elem)
	}
	for i, e := range values {
		t, v := g.typed(e, elem)
		if t != elem {
			fail(s.Line, "im %s steht ein %s", s.Type, t)
		}
		at := g.op("getelementptr inbounds %s, ptr %s, i64 %d", llType[elem], p, i)
		g.emit("store %s %s, ptr %s", llType[t], v, at)
	}
	g.own("call void @tachys_free(ptr %s)", p)
	return variable{typ: s.Type, ptr: p, size: size, constant: s.Const}
}

// fill setzt jedes Element auf seinen Startwert (leere Strings statt NULL).
func (g *gen) fill(p, size, elem string) {
	i := g.alloca("int")
	head, body, done := g.name("head"), g.name("body"), g.name("done")
	g.emit("store i32 0, ptr %s", i)
	g.emit("br label %%%s", head)
	g.label(head)
	n := g.op("load i32, ptr %s", i)
	g.emit("br i1 %s, label %%%s, label %%%s", g.op("icmp slt i32 %s, %s", n, size), body, done)
	g.label(body)
	g.emit("store %s %s, ptr %s", llType[elem], g.zero(elem), g.op("getelementptr %s, ptr %s, i32 %s", llType[elem], p, n))
	g.emit("store i32 %s, ptr %s", g.op("add i32 %s, 1", n), i)
	g.emit("br label %%%s", head)
	g.label(done)
}

func (g *gen) boolean(e *Expr) string {
	t, v := g.value(e)
	if t != "bool" {
		fail(e.Line, "bool erwartet, %s gefunden", t)
	}
	return v
}

// logic wertet die rechte Seite nur aus, wenn es nötig ist (wie in C).
func (g *gen) logic(e *Expr) string {
	res := g.alloca("bool")
	right, done := g.name("right"), g.name("done")
	a := g.boolean(e.Args[0])
	g.emit("store i1 %s, ptr %s", a, res)
	if e.Text == "&&" {
		g.emit("br i1 %s, label %%%s, label %%%s", a, right, done)
	} else {
		g.emit("br i1 %s, label %%%s, label %%%s", a, done, right)
	}
	g.label(right)
	g.emit("store i1 %s, ptr %s", g.boolean(e.Args[1]), res)
	g.emit("br label %%%s", done)
	g.label(done)
	return g.op("load i1, ptr %s", res)
}

// block erzeugt Anweisungen in einem eigenen Sichtbarkeitsbereich.
func (g *gen) block(list []*Stmt) {
	g.scopes = append(g.scopes, map[string]variable{})
	g.owned = append(g.owned, nil)
	for _, s := range list {
		g.stmt(s)
	}
	g.free(len(g.owned) - 1)
	g.owned = g.owned[:len(g.owned)-1]
	g.scopes = g.scopes[:len(g.scopes)-1]
}

func (g *gen) stmt(s *Stmt) {
	switch s.Kind {
	case "CALL":
		if t, _ := g.call(s.Value); strings.HasSuffix(t, "[]") {
			fail(s.Line, "das Array aus %s muss in einer Variable landen", s.Value.Text)
		}
	case "RETURN":
		if strings.HasSuffix(g.current.Ret, "[]") {
			g.returnArray(s)
			return
		}
		var t, v = "void", ""
		if s.Value != nil {
			t, v = g.typed(s.Value, g.current.Ret)
		}
		if t != g.current.Ret {
			fail(s.Line, "return liefert %s, erwartet wird %s", t, g.current.Ret)
		}
		g.free(0)
		switch {
		case g.current.Name == "main":
			g.emit("ret i32 0")
		case t == "void":
			g.emit("ret void")
		default:
			g.emit("ret %s %s", llType[t], v)
		}
		g.label(g.name("after"))
	case "BREAK", "CONTINUE":
		if len(g.loops) == 0 {
			fail(s.Line, "break und continue gehen nur in Schleifen")
		}
		l := g.loops[len(g.loops)-1]
		target, depth := l.cont, l.cdepth
		if s.Kind == "BREAK" {
			target, depth = l.brk, l.depth
		}
		if target == "" {
			fail(s.Line, "%s geht hier nicht", strings.ToLower(s.Kind))
		}
		g.free(depth)
		g.emit("br label %%%s", target)
		g.label(g.name("after"))
	case "BLOCK":
		if s.Unsafe {
			g.unsafe++
			g.block(s.Body)
			g.unsafe--
			return
		}
		g.block(s.Body)
	case "SWITCH":
		g.switchStmt(s)
	case "MULTI":
		for _, x := range s.Body {
			g.stmt(x)
		}
	case "GO":
		g.spawn(s)
	case "SEND":
		g.send(s)
	case "SELECT":
		g.selectStmt(s)
	case "RECV2": // v, ok = <-c
		t, v, ok := g.recv(s.Value)
		g.bind(s.Name, t, v)
		g.bind(s.Reduce, "bool", ok)
	case "DEFER":
		d := deferred{s.Body[0], append([]map[string]variable{}, g.scopes...)}
		g.deferred = append(g.deferred, d)
		g.own("defer:%s", strconv.Itoa(len(g.deferred)-1))
	case "DECL":
		scope := g.scopes[len(g.scopes)-1]
		if _, ok := scope[s.Name]; ok {
			fail(s.Line, "%s ist schon deklariert", s.Name)
		}
		if s.Type == "" { // Typ kommt vom Wert (range, mehrere Rückgabewerte)
			t, v := g.value(s.Value)
			if st := g.structs[t]; s.Count > 0 && (st == nil || !strings.HasPrefix(t, "tuple") || len(st.Fields) != s.Count) {
				fail(s.Line, "links stehen %d Namen, so viele Werte kommen rechts nicht zurück", s.Count)
			}
			if t == "void" || isSlice(t) && s.Value.Kind != "RECV" {
				fail(s.Line, "%s geht hier nicht", t)
			}
			g.bind(s.Name, t, v)
			return
		}
		if isChan(s.Type) {
			if s.Value == nil {
				fail(s.Line, "%s braucht make(chan %s, Plätze)", s.Name, elemOf(s.Type))
			}
			t, v := g.value(s.Value)
			if t != s.Type {
				fail(s.Line, "%s ist %s, der Wert ist %s", s.Name, s.Type, t)
			}
			p := g.home(s.Name, t)
			g.emit("store ptr %s, ptr %s", v, p)
			scope[s.Name] = variable{typ: t, ptr: p, constant: s.Const}
			return
		}
		if s.Type == "builder" || s.Type == "reader" {
			if s.Value == nil {
				fail(s.Line, "%s braucht strings.NewBuilder() oder strings.NewReader(s)", s.Name)
			}
			t, v := g.value(s.Value)
			if t != s.Type {
				fail(s.Line, "%s ist %s, der Wert ist %s", s.Name, s.Type, t)
			}
			scope[s.Name] = variable{typ: t, ptr: v, constant: s.Const}
			return
		}
		if s.Type == "file" {
			v := s.Value
			if v == nil || v.Kind != "CALL" || v.Text != "io.Open" {
				fail(s.Line, `eine Datei beginnt mit io.Open("name", "r")`)
			}
			_, f := g.value(v)
			g.own("call void @io_drop(ptr %s)", f)
			scope[s.Name] = variable{typ: "file", ptr: f, constant: s.Const}
			return
		}
		if isMap(s.Type) {
			scope[s.Name] = g.declareMap(s)
			return
		}
		if strings.HasSuffix(s.Type, "[]") {
			if g.bitsets[s.Name] {
				scope[s.Name] = g.declareBitset(s)
				return
			}
			v := g.declareArray(s)
			if g.growing[s.Name] {
				v = g.growable(v)
			}
			scope[s.Name] = v
			return
		}
		var t, v string
		if s.Value != nil {
			t, v = g.typed(s.Value, s.Type)
		} else { // ohne Wert: 0, false, "" oder ein leeres struct
			t, v = s.Type, g.zero(s.Type)
		}
		if t != s.Type {
			fail(s.Line, "%s ist %s, der Wert ist %s", s.Name, s.Type, t)
		}
		p := g.home(s.Name, t)
		g.emit("store %s %s, ptr %s", llType[t], v, p)
		scope[s.Name] = variable{typ: t, ptr: p, constant: s.Const}
	case "ASSIGN":
		if v := g.peek(s.Name); v.bits {
			g.writeBit(v, s)
			return
		}
		if b := g.building[s.Name]; b != "" {
			t, v := g.value(s.Value)
			if t != "string" {
				fail(s.Line, "%s zwischen string und %s", s.Op, t)
			}
			g.emit("call void @st_write(ptr %s, ptr %s)", b, v)
			return
		}
		dst := g.lookup(s.Name, s.Line)
		if dst.constant {
			fail(s.Line, "%s ist const", s.Name)
		}
		if isHandle(dst.typ) {
			fail(s.Line, "%s kann man nicht neu zuweisen", dst.typ)
		}
		if isMap(dst.typ) {
			if s.Path != nil || s.Deref {
				fail(s.Line, "so kann man eine map nicht ändern")
			}
			g.mapAssign(s, dst)
			return
		}
		if s.Index != nil {
			if dst.size != "" {
				dst.typ, dst.ptr = g.element(s.Name, s.Index, s.Line)
			} else {
				dst.typ, dst.ptr = g.at(dst.typ, dst.ptr, s.Index, s.Line)
			}
		} else if dst.size != "" {
			fail(s.Line, "ein Array kann man nicht neu zuweisen")
		}
		for _, step := range s.Path {
			if step.Index != nil {
				dst.typ, dst.ptr = g.at(dst.typ, dst.ptr, step.Index, s.Line)
			} else {
				dst.typ, dst.ptr = g.member(dst.typ, dst.ptr, step.Field, s.Line)
			}
		}
		if s.Deref {
			if !isPointer(dst.typ) {
				fail(s.Line, "* geht nur mit einem Zeiger")
			}
			dst.ptr = g.op("load ptr, ptr %s", dst.ptr)
			dst.typ = strings.TrimSuffix(dst.typ, "*")
		}
		var t, v string
		switch s.Op {
		case "=":
			t, v = g.typed(s.Value, dst.typ)
		default:
			t, v = dst.typ, "1"
			switch {
			case s.Value != nil:
				t, v = g.typed(s.Value, dst.typ)
			case isFloat(dst.typ):
				v = "1.0"
			case !isInt(dst.typ):
				fail(s.Line, "%s geht nicht mit %s", s.Op, dst.typ)
			}
			if t != dst.typ {
				fail(s.Line, "%s zwischen %s und %s", s.Op, dst.typ, t)
			}
			old := g.op("load %s, ptr %s", llType[dst.typ], dst.ptr)
			t, v = g.binary(s.Op[:len(s.Op)-1], dst.typ, old, v, s.Line)
		}
		if t != dst.typ {
			fail(s.Line, "%s ist %s, der Wert ist %s", s.Name, dst.typ, t)
		}
		g.emit("store %s %s, ptr %s", llType[t], v, dst.ptr)
	case "IF":
		then, other, done := g.name("then"), g.name("else"), g.name("done")
		g.emit("br i1 %s, label %%%s, label %%%s", g.boolean(s.Value), then, other)
		g.label(then)
		g.block(s.Body)
		g.emit("br label %%%s", done)
		g.label(other)
		g.block(s.Else)
		g.emit("br label %%%s", done)
		g.label(done)
	case "LOOP": // for und while
		if s.RangeList != "" {
			if c := g.lookup(s.RangeList, s.Line); isChan(c.typ) {
				g.chanLoop(s, c)
				return
			}
		}
		if s.Par {
			g.parFor(s)
			return
		}
		g.scopes = append(g.scopes, map[string]variable{})
		if s.Init != nil {
			g.stmt(s.Init)
		}
		names := g.appended(s)
		var builders []variable
		for _, name := range names {
			v := g.lookup(name, s.Line)
			b := g.op("call ptr @st_newbuilder()")
			g.emit("call void @st_write(ptr %s, ptr %s)", b, g.op("load ptr, ptr %s", v.ptr))
			g.building[name] = b
			builders = append(builders, v)
		}
		head, body, done := g.name("head"), g.name("body"), g.name("done")
		g.emit("br label %%%s", head)
		g.label(head)
		cond := "true"
		if s.Value != nil {
			cond = g.boolean(s.Value)
		}
		g.emit("br i1 %s, label %%%s, label %%%s", cond, body, done)
		g.label(body)
		next := g.name("next")
		g.loops = append(g.loops, loop{brk: done, cont: next, depth: len(g.owned), cdepth: len(g.owned)})
		g.block(s.Body)
		g.loops = g.loops[:len(g.loops)-1]
		g.emit("br label %%%s", next)
		g.label(next)
		if s.Post != nil {
			g.stmt(s.Post)
		}
		g.emit("br label %%%s", head)
		g.label(done)
		// den fertigen String zurückschreiben
		for n, name := range names {
			g.emit("store ptr %s, ptr %s", g.op("call ptr @st_text(ptr %s)", g.building[name]), builders[n].ptr)
			delete(g.building, name)
		}
		g.scopes = g.scopes[:len(g.scopes)-1]
	}
}

// returns prüft, ob jeder Weg durch die Liste mit return endet.
func returns(list []*Stmt) bool {
	if len(list) == 0 {
		return false
	}
	s := list[len(list)-1]
	switch s.Kind {
	case "RETURN":
		return true
	case "BLOCK":
		return returns(s.Body)
	case "IF":
		return returns(s.Body) && returns(s.Else)
	case "SELECT":
		all := len(s.Cases) > 0
		for _, c := range s.Cases {
			all = all && returns(c.Body)
			walk(c.Body, func(t *Stmt) { all = all && t.Kind != "BREAK" }, func(*Expr) {})
		}
		return all
	case "SWITCH":
		def, all := false, true
		for _, c := range s.Cases {
			def = def || c.Values == nil
			all = all && returns(c.Body)
			walk(c.Body, func(t *Stmt) { all = all && t.Kind != "BREAK" }, func(*Expr) {})
		}
		return def && all
	}
	return false
}

func (g *gen) function(f *Func) string {
	g.findGrowing(f)
	g.findEscaping(f)
	g.building, g.hasDefer = map[string]string{}, false
	g.bitsets = findBitsets(f)
	walk(f.Body, func(s *Stmt) { g.hasDefer = g.hasDefer || s.Kind == "DEFER" }, func(*Expr) {})
	g.allocas.Reset()
	g.code.Reset()
	g.current = f
	scope := map[string]variable{}
	g.scopes, g.owned = []map[string]variable{g.global, scope}, [][]string{nil}
	var params []string
	for _, p := range f.Params {
		if _, ok := scope[p.Name]; ok {
			fail(f.Line, "Parameter %s doppelt", p.Name)
		}
		reg := g.name("%a")
		if strings.HasSuffix(p.Type, "[]") {
			size := g.name("%len")
			attr := "ptr noalias "
			if g.structs[strings.TrimSuffix(p.Type, "[]")] != nil {
				attr = "ptr " // Zeiger dürfen in struct-Arrays zeigen
			}
			params = append(params, attr+reg, "i32 "+size)
			scope[p.Name] = variable{typ: p.Type, ptr: reg, size: size, constant: p.Const}
			continue
		}
		params = append(params, llType[p.Type]+" "+reg)
		if isRef(p.Type) {
			scope[p.Name] = variable{typ: p.Type, ptr: reg, constant: p.Const}
			continue
		}
		at := g.home(p.Name, p.Type)
		g.emit("store %s %s, ptr %s", llType[p.Type], reg, at)
		scope[p.Name] = variable{typ: p.Type, ptr: at, constant: p.Const}
	}
	g.block(f.Body)
	ret, name, end := llType[f.Ret], "tc_"+f.Name, "ret void"
	switch {
	case f.Name == "main":
		ret, name, end = "i32", "main", "ret i32 0"
	case f.Ret != "void":
		if !returns(f.Body) {
			fail(f.Line, "in %s fehlt ein return", f.Name)
		}
		end = "unreachable"
	}
	linkage := "internal "
	if f.Name == "main" {
		linkage = ""
	}
	attrs := "#0"
	if structArrays(f) {
		attrs = "#1"
	}
	return fmt.Sprintf("define "+linkage+"%s @%s(%s) "+attrs+" {\nentry:\n%s%s  %s\n}\n\n", ret, name, strings.Join(params, ", "), g.allocas.String(), g.code.String(), end)
}

// targetAttrs: für welche CPU clang baut. Ohne sie darf clang die Laufzeit
// nicht in unsere Funktionen einsetzen (Inlining).
var targetAttrs string

func Generate(prog *Program) (ir string, err error) {
	funcs := prog.Funcs
	defer func() {
		if r := recover(); r != nil {
			err = r.(error)
		}
	}()
	g := &gen{funcs: map[string]*Func{}}
	types := g.declareTypes(prog)
	for _, f := range funcs {
		if _, ok := g.funcs[f.Name]; ok || f.Name == "len" || f.Name == "has" || f.Name == "delete" {
			fail(f.Line, "%s gibt es schon", f.Name)
		}
		g.funcs[f.Name] = f
	}
	for _, f := range funcs {
		if isMap(f.Ret) {
			return "", fmt.Errorf("Zeile %d: map kann man nicht zurückgeben", f.Line)
		}
	}
	if m, ok := g.funcs["main"]; !ok || m.Ret != "void" || len(m.Params) != 0 {
		return "", fmt.Errorf("void main() fehlt")
	}
	g.registerAll(funcs)
	g.declareGlobals(prog.Globals)
	g.changesGlobals = g.writers(funcs)
	g.usesChannels = channelUsers(funcs)
	g.racy = g.racyReads(funcs)
	var out strings.Builder
	for _, f := range funcs {
		out.WriteString(g.function(f))
	}
	return types + g.globals.String() + "\ndeclare void @fmt_long(i64)\ndeclare void @fmt_ulong(i64)\ndeclare void @fmt_double(double)\ndeclare void @fmtf_long(ptr, i64)\ndeclare void @fmt_char(i32)\ndeclare ptr @str_from(ptr, i32)\ndeclare void @map_delete(ptr, ptr)\ndeclare ptr @tachys_calloc_atomic(i64, i64)\ndeclare ptr @memmove(ptr, ptr, i64)\ndeclare ptr @tachys_append(ptr, ptr, ptr, i64)\ndeclare void @tachys_free_slot(ptr)\ndeclare ptr @tachys_realloc(ptr, i64)\ndeclare void @tachys_bounds(i64, i64, i32, ptr) noreturn cold\ndeclare ptr @map_new(i64, i64, i32)\ndeclare ptr @map_find(ptr, ptr)\ndeclare ptr @map_insert(ptr, ptr)\ndeclare ptr @map_keys(ptr, ptr)\ndeclare void @tachys_panic(ptr) noreturn\ndeclare void @tachys_trap(ptr, ptr, i32) noreturn cold\ndeclare ptr @tachys_append_atomic(ptr, ptr, ptr, i64)\ndeclare void @tachys_go(ptr, ptr)\ndeclare ptr @chan_new(i64, i32)\ndeclare void @chan_send(ptr, ptr)\ndeclare i32 @chan_recv(ptr, ptr)\ndeclare i32 @chan_select(ptr, i32, i32, ptr)\ndeclare void @chan_close(ptr)\ndeclare i32 @chan_cap(ptr)\ndeclare ptr @tachys_clone(ptr, i64, i32)\ndeclare ptr @map_clone(ptr)\ndeclare i32 @chan_len(ptr)\ndeclare void @tachys_lock()\ndeclare ptr @memcpy(ptr, ptr, i64)\ndeclare void @tachys_unlock()\ndeclare void @fmt_int(i32)\ndeclare void @fmt_float(double)\ndeclare void @fmt_bool(i32)\ndeclare void @fmt_str(ptr)\ndeclare void @fmt_print()\ndeclare ptr @fmt_take()\ndeclare ptr @str_concat(ptr, ptr)\ndeclare i32 @strcmp(ptr, ptr)\ndeclare i64 @strlen(ptr)\ndeclare void @map_free(ptr)\ndeclare i32 @map_len(ptr)\ndeclare i32 @map_has(ptr, ptr)\ndeclare ptr @tachys_calloc(i64, i64)\ndeclare void @tachys_free(ptr)\ndeclare void @tachys_par(i32, i32, ptr, ptr)\n\n" + saturateDeclarations() + libDeclarations() + out.String() + g.extra.String() + "\nattributes #0 = { nounwind " + targetAttrs + "}\n" +
		"attributes #1 = { nounwind \"prefer-vector-width\"=\"128\" " + targetAttrs + "}\n", nil
}
