// Die Funktionen der Bibliotheken fmt und io, die direkt in C liegen.
package main

import (
	"fmt"
	"strings"
)

type libFunc struct {
	c      string // Name in der C-Laufzeit
	ret    string
	params []string
}

var library = map[string]libFunc{
	"strings.NewBuilder":    {"st_newbuilder", "builder", []string{}},
	"strings.Write":         {"st_write", "void", []string{"builder", "string"}},
	"strings.WriteByte":     {"st_writebyte", "void", []string{"builder", "char"}},
	"strings.Text":          {"st_text", "string", []string{"builder"}},
	"strings.BuilderLen":    {"st_builderlen", "int", []string{"builder"}},
	"strings.Reset":         {"st_reset", "void", []string{"builder"}},
	"strings.NewReader":     {"st_newreader", "reader", []string{"string"}},
	"strings.ReadByte":      {"st_readbyte", "int", []string{"reader"}},
	"strings.UnreadByte":    {"st_unreadbyte", "void", []string{"reader"}},
	"strings.ReadRune":      {"st_readrune", "int", []string{"reader"}},
	"strings.Seek":          {"st_seek", "void", []string{"reader", "int"}},
	"strings.ReaderLen":     {"st_readerlen", "int", []string{"reader"}},
	"strings.ReplacePairs":  {"st_replacepairs", "string", []string{"string", "string[]"}},
	"strings.IndexFunc":     {"st_indexfunc", "int", []string{"string", "pred"}},
	"strings.LastIndexFunc": {"st_lastindexfunc", "int", []string{"string", "pred"}},
	"strings.ContainsFunc":  {"st_containsfunc", "bool", []string{"string", "pred"}},
	"strings.TrimFunc":      {"st_trimfunc", "string", []string{"string", "pred"}},
	"strings.TrimLeftFunc":  {"st_trimleftfunc", "string", []string{"string", "pred"}},
	"strings.TrimRightFunc": {"st_trimrightfunc", "string", []string{"string", "pred"}},
	"strings.FieldsFunc":    {"st_fieldsfunc", "string[]", []string{"string", "pred"}},
	"strings.Map":           {"st_map", "string", []string{"mapper", "string"}},
	"strings.Contains":      {"st_contains", "bool", []string{"string", "string"}},
	"strings.ContainsAny":   {"st_containsany", "bool", []string{"string", "string"}},
	"strings.HasPrefix":     {"st_hasprefix", "bool", []string{"string", "string"}},
	"strings.HasSuffix":     {"st_hassuffix", "bool", []string{"string", "string"}},
	"strings.EqualFold":     {"st_equalfold", "bool", []string{"string", "string"}},
	"strings.ContainsByte":  {"st_containsbyte", "bool", []string{"string", "char"}},
	"strings.Index":         {"st_index", "int", []string{"string", "string"}},
	"strings.LastIndex":     {"st_lastindex", "int", []string{"string", "string"}},
	"strings.IndexAny":      {"st_indexany", "int", []string{"string", "string"}},
	"strings.LastIndexAny":  {"st_lastindexany", "int", []string{"string", "string"}},
	"strings.Count":         {"st_count", "int", []string{"string", "string"}},
	"strings.Compare":       {"st_compare", "int", []string{"string", "string"}},
	"strings.Span":          {"st_span", "int", []string{"string", "string"}},
	"strings.CSpan":         {"st_cspan", "int", []string{"string", "string"}},
	"strings.IndexByte":     {"st_indexbyte", "int", []string{"string", "char"}},
	"strings.LastIndexByte": {"st_lastindexbyte", "int", []string{"string", "char"}},
	"strings.CompareN":      {"st_comparen", "int", []string{"string", "string", "int"}},
	"strings.ToUpper":       {"st_toupper", "string", []string{"string"}},
	"strings.ToLower":       {"st_tolower", "string", []string{"string"}},
	"strings.TrimSpace":     {"st_trimspace", "string", []string{"string"}},
	"strings.Trim":          {"st_trim", "string", []string{"string", "string"}},
	"strings.TrimLeft":      {"st_trimleft", "string", []string{"string", "string"}},
	"strings.TrimRight":     {"st_trimright", "string", []string{"string", "string"}},
	"strings.TrimPrefix":    {"st_trimprefix", "string", []string{"string", "string"}},
	"strings.TrimSuffix":    {"st_trimsuffix", "string", []string{"string", "string"}},
	"strings.Before":        {"st_before", "string", []string{"string", "string"}},
	"strings.After":         {"st_after", "string", []string{"string", "string"}},
	"strings.Sub":           {"st_sub", "string", []string{"string", "int", "int"}},
	"strings.Repeat":        {"st_repeat", "string", []string{"string", "int"}},
	"strings.Replace":       {"st_replace", "string", []string{"string", "string", "string", "int"}},
	"strings.ReplaceAll":    {"st_replaceall", "string", []string{"string", "string", "string"}},
	"strings.Split":         {"st_split", "string[]", []string{"string", "string"}},
	"strings.SplitAfter":    {"st_splitafter", "string[]", []string{"string", "string"}},
	"strings.SplitN":        {"st_splitn", "string[]", []string{"string", "string", "int"}},
	"strings.SplitAfterN":   {"st_splitaftern", "string[]", []string{"string", "string", "int"}},
	"strings.Fields":        {"st_fields", "string[]", []string{"string"}},
	"strings.Join":          {"st_join", "string", []string{"string[]", "string"}},

	"fmt.ReadLine":  {"in_readline", "string", nil},
	"fmt.ReadInt":   {"in_readint", "int", nil},
	"fmt.ReadFloat": {"in_readfloat", "float", nil},
	"fmt.ReadByte":  {"in_readbyte", "int", nil},
	"fmt.EOF":       {"in_eof", "bool", nil},
	"fmt.PutByte":   {"out_putbyte", "void", []string{"int"}},
	"fmt.ToInt":     {"str_toint", "int", []string{"string"}},
	"fmt.ToFloat":   {"str_tofloat", "float", []string{"string"}},

	"io.Open":      {"io_open", "file", []string{"string", "string"}},
	"io.Close":     {"io_close", "void", []string{"file"}},
	"io.Ok":        {"io_ok", "bool", []string{"file"}},
	"io.EOF":       {"io_eof", "bool", []string{"file"}},
	"io.Error":     {"io_error", "bool", []string{"file"}},
	"io.ReadLine":  {"io_readline", "string", []string{"file"}},
	"io.ReadByte":  {"io_readbyte", "int", []string{"file"}},
	"io.WriteByte": {"io_writebyte", "void", []string{"file", "int"}},
	"io.Seek":      {"io_seek", "void", []string{"file", "int"}},
	"io.Rewind":    {"io_rewind", "void", []string{"file"}},
	"io.Tell":      {"io_tell", "int", []string{"file"}},
	"io.Remove":    {"io_remove", "bool", []string{"string"}},
	"io.Rename":    {"io_rename", "bool", []string{"string", "string"}},
}

// Im C-Code ist bool ein int.
func cType(t string) string {
	if t == "bool" {
		return "i32"
	}
	return llType[t]
}

func libDeclarations() string {
	var b strings.Builder
	for _, f := range library {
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
			if a.Kind != "IDENT" || g.lookup(a.Text, a.Line).typ != want {
				fail(e.Line, "%s erwartet eine Variable vom Typ %s", e.Text, want)
			}
			v := g.lookup(a.Text, a.Line)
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
