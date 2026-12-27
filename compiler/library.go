// Die Funktionen der Bibliotheken fmt und io, die direkt in C liegen.
package compiler

import (
	"fmt"
	"strings"
)

type libFunc struct {
	c      string // Name in der C-Laufzeit
	ret    string
	params []string
}

// library wird aus den Header-Dateien in lib/ gefüllt (siehe headers.go).
var library = map[string]libFunc{}

// Im C-Code ist bool ein int.
func cType(t string) string {
	if t == "bool" {
		return "i32"
	}
	return llType[t]
}

func libDeclarations() string {
	var b strings.Builder
	seen := map[string]bool{} // zwei Namen dürfen dieselbe C-Funktion nutzen
	for _, f := range library {
		if seen[f.c] {
			continue
		}
		seen[f.c] = true
		var params []string
		for _, p := range f.params {
			switch {
			case strings.HasSuffix(p, "[]"):
				params = append(params, "ptr", "i32")
			case p == "pred" || p == "mapper":
				params = append(params, "ptr")
			case p == "char": // C erwartet ein int
				params = append(params, "i32")
			default:
				params = append(params, cType(p))
			}
		}
		ret := cType(f.ret)
		if strings.HasSuffix(f.ret, "[]") {
			params, ret = append(params, "ptr"), "ptr"
		}
		fmt.Fprintf(&b, "declare %s @%s(%s)\n", ret, f.c, strings.Join(params, ", "))
	}
	b.WriteString("declare void @io_drop(ptr)\ndeclare void @fmt_write(ptr)\n")
	b.WriteString("declare void @fmtf_int(ptr, i32)\ndeclare void @fmtf_float(ptr, double)\ndeclare void @fmtf_str(ptr, ptr)\n")
	return b.String()
}

func (g *gen) handleArg(e *Expr, want string) string {
	if e.Kind != "IDENT" || g.lookup(e.Text, e.Line).typ != want {
		fail(e.Line, "hier wird eine Variable vom Typ %s erwartet", want)
	}
	return g.lookup(e.Text, e.Line).ptr
}

// funcArg prüft eine übergebene Funktion: bool f(char c) oder char f(char c).
func (g *gen) funcArg(e *Expr, want string) string {
	ret := "bool"
	if want == "mapper" {
		ret = "char"
	}
	f := g.funcs[e.Text]
	if e.Kind != "IDENT" || f == nil || f.Ret != ret || len(f.Params) != 1 || f.Params[0].Type != "char" {
		fail(e.Line, "hier wird eine Funktion der Form %s name(char c) erwartet", ret)
	}
	return "@tc_" + f.Name
}

func (g *gen) libCall(e *Expr, f libFunc) (string, string) {
	if len(e.Args) != len(f.params) {
		fail(e.Line, "%s braucht %d Werte", e.Text, len(f.params))
	}
	var args []string
	for i, want := range f.params {
		if want == "pred" || want == "mapper" {
			args = append(args, "ptr "+g.funcArg(e.Args[i], want))
			continue
		}
		if isHandle(want) {
			args = append(args, "ptr "+g.handleArg(e.Args[i], want))
			continue
		}
		if strings.HasSuffix(want, "[]") {
			a := e.Args[i]
			if a.Kind != "IDENT" || g.lookup(a.Text, a.Line).typ != strings.TrimPrefix(want, "const ") {
				fail(e.Line, "%s erwartet eine Variable vom Typ %s", e.Text, want)
			}
			v := g.lookup(a.Text, a.Line)
			if v.constant && !strings.HasPrefix(want, "const ") {
				fail(e.Line, "%s ist const", a.Text)
			}
			args = append(args, "ptr "+v.ptr, "i32 "+v.size)
			continue
		}
		t, v := g.typed(e.Args[i], want)
		if t != want {
			fail(e.Line, "%s erwartet %s, nicht %s", e.Text, want, t)
		}
		if t == "char" {
			t, v = "int", g.op("zext i8 %s to i32", v)
		}
		args = append(args, llType[t]+" "+v)
	}
	if strings.HasSuffix(f.ret, "[]") {
		length := g.alloca("int")
		args = append(args, "ptr "+length)
		data := g.op("call ptr @%s(%s)", f.c, strings.Join(args, ", "))
		pair := g.op("insertvalue { ptr, i32 } undef, ptr %s, 0", data)
		n := g.op("load i32, ptr %s", length)
		return f.ret, g.op("insertvalue { ptr, i32 } %s, i32 %s, 1", pair, n)
	}
	code := fmt.Sprintf("call %s @%s(%s)", cType(f.ret), f.c, strings.Join(args, ", "))
	switch f.ret {
	case "void":
		g.emit("%s", code)
		return "void", ""
	case "bool":
		return "bool", g.op("icmp ne i32 %s, 0", g.op("%s", code))
	}
	return f.ret, g.op("%s", code)
}
