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
			params = append(params, cType(p))
		}
		fmt.Fprintf(&b, "declare %s @%s(%s)\n", cType(f.ret), f.c, strings.Join(params, ", "))
	}
	b.WriteString("declare void @io_drop(ptr)\ndeclare void @fmt_write(ptr)\n")
	b.WriteString("declare void @fmtf_int(ptr, i32)\ndeclare void @fmtf_float(ptr, double)\ndeclare void @fmtf_str(ptr, ptr)\n")
	return b.String()
}

func (g *gen) fileArg(e *Expr) string {
	if e.Kind != "IDENT" || g.lookup(e.Text, e.Line).typ != "file" {
		fail(e.Line, "hier wird eine Datei erwartet")
	}
	return g.lookup(e.Text, e.Line).ptr
}

func (g *gen) libCall(e *Expr, f libFunc) (string, string) {
	if len(e.Args) != len(f.params) {
		fail(e.Line, "%s braucht %d Werte", e.Text, len(f.params))
	}
	var args []string
	for i, want := range f.params {
		if want == "file" {
			args = append(args, "ptr "+g.fileArg(e.Args[i]))
			continue
		}
		t, v := g.value(e.Args[i])
		if t != want {
			fail(e.Line, "%s erwartet %s, nicht %s", e.Text, want, t)
		}
		args = append(args, llType[t]+" "+v)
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
