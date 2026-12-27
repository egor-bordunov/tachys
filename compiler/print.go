// Ausgabe mit Platzhaltern (Laufzeit: rt/fmt.c).
package compiler

import (
	"regexp"
	"strings"
)

// {typ} oder {typ:angabe}, z. B. {float:.2}, {int:05}, {int:x}, {string:-8}
var placeholder = regexp.MustCompile(`\{(int|float|string|bool|char)(?::([^{}]*))?\}`)

var specs = map[string]*regexp.Regexp{
	"char":   regexp.MustCompile(`^(-?(?:[1-9]\d{0,2})?)()$`),
	"int":    regexp.MustCompile(`^(-?0?\d{0,3})([xXo]?)$`),
	"float":  regexp.MustCompile(`^(-?0?\d{0,3}(?:\.\d{1,2})?)()$`),
	"string": regexp.MustCompile(`^(-?(?:[1-9]\d{0,2})?)()$`),
	"bool":   regexp.MustCompile(`^(-?(?:[1-9]\d{0,2})?)()$`),
}

func (g *gen) push(line int, t, v, spec string) {
	switch t {
	case "int:8", "int:16", "uint:8", "uint:16":
		t, v = "int", g.extend(t, v, "i32")
	case "uint", "uint:64":
		if t == "uint" {
			v = g.op("zext i32 %s to i64", v)
		}
		if spec == "" {
			g.emit("call void @fmt_ulong(i64 %s)", v)
			return
		}
		m := specs["int"].FindStringSubmatch(spec)
		if m == nil {
			fail(line, "ungültige Angabe %q für uint", spec)
		}
		conv := "u"
		if m[2] != "" {
			conv = m[2]
		}
		g.emit("call void @fmtf_long(ptr %s, i64 %s)", g.text("%"+m[1]+"ll"+conv), v)
		return
	case "float:64":
		if spec == "" {
			g.emit("call void @fmt_double(double %s)", v)
		} else {
			m := specs["float"].FindStringSubmatch(spec)
			if m == nil {
				fail(line, "ungültige Angabe %q für float", spec)
			}
			g.emit("call void @fmtf_float(ptr %s, double %s)", g.text("%"+m[1]+"f"), v)
		}
		return
	case "int:64":
		if spec == "" {
			g.emit("call void @fmt_long(i64 %s)", v)
			return
		}
		m := specs["int"].FindStringSubmatch(spec)
		if m == nil {
			fail(line, "ungültige Angabe %q für int", spec)
		}
		conv := "d"
		if m[2] != "" {
			conv = m[2]
		}
		g.emit("call void @fmtf_long(ptr %s, i64 %s)", g.text("%"+m[1]+"ll"+conv), v)
		return
	case "char":
		c := g.op("zext i8 %s to i32", v)
		if spec == "" {
			g.emit("call void @fmt_char(i32 %s)", c)
			return
		}
		m := specs["char"].FindStringSubmatch(spec)
		if m == nil {
			fail(line, "ungültige Angabe %q für char", spec)
		}
		g.emit("call void @fmtf_int(ptr %s, i32 %s)", g.text("%"+m[1]+"c"), c)
		return
	}
	conv := map[string]string{"int": "d", "float": "f", "string": "s", "bool": "s"}[t]
	if conv == "" {
		fail(line, "%s kann man nicht ausgeben", t)
	}
	if t == "bool" {
		v = g.op("select i1 %s, ptr %s, ptr %s", v, g.text("true"), g.text("false"))
		t = "string"
	}
	if t == "float" {
		v = g.op("fpext float %s to double", v)
	}
	ll := map[string]string{"int": "i32", "float": "double", "string": "ptr"}[t]
	name := map[string]string{"int": "int", "float": "float", "string": "str"}[t]
	if spec == "" {
		g.emit("call void @fmt_%s(%s %s)", name, ll, v)
		return
	}
	m := specs[t].FindStringSubmatch(spec)
	if m == nil {
		fail(line, "ungültige Angabe %q für %s", spec, t)
	}
	if m[2] != "" {
		conv = m[2]
	}
	g.emit("call void @fmtf_%s(ptr %s, %s %s)", name, g.text("%"+m[1]+conv), ll, v)
}

// format füllt den Puffer mit den Werten eines Print-Aufrufs.
func (g *gen) format(line int, args []*Expr, newline bool) {
	var text string
	var holes [][]int
	if len(args) > 0 && args[0].Kind == "STRING" {
		text = unquote(args[0])
		holes = placeholder.FindAllStringSubmatchIndex(text, -1)
	}
	values := args
	if len(holes) > 0 {
		values = args[1:]
		if len(holes) != len(values) {
			fail(line, "%d Platzhalter, aber %d Werte", len(holes), len(values))
		}
	}
	part := func(i, group int) string {
		if holes[i][group*2] < 0 {
			return ""
		}
		return text[holes[i][group*2]:holes[i][group*2+1]]
	}
	// Erst alle Werte berechnen, dann erst in den Puffer schreiben.
	var types, regs []string
	for i, a := range values {
		t, v := g.value(a)
		if g.enums[t] { // enum wird mit seinem Namen ausgegeben
			t, v = "string", g.enumName(t, v)
		}
		if len(holes) > 0 && t != part(i, 1) && !(isInt(t) && part(i, 1) == "int") && !(isFloat(t) && part(i, 1) == "float") {
			fail(line, "Platzhalter {%s} bekommt %s", part(i, 1), t)
		}
		types, regs = append(types, t), append(regs, v)
	}
	literal := func(s string) {
		if s != "" {
			g.push(line, "string", g.text(s), "")
		}
	}
	last := 0
	for i := range types {
		spec := ""
		if len(holes) > 0 {
			literal(text[last:holes[i][0]])
			last = holes[i][1]
			spec = part(i, 2)
		} else if i > 0 {
			literal(" ")
		}
		g.push(line, types[i], regs[i], spec)
	}
	if len(holes) > 0 {
		literal(text[last:])
	}
	if newline {
		literal("\n")
	}
}

// libraryCall behandelt alle Aufrufe von fmt.x und io.x.
func (g *gen) libraryCall(e *Expr) (string, string) {
	if f, ok := library[e.Text]; ok {
		return g.libCall(e, f)
	}
	newline := strings.HasSuffix(e.Text, "ln")
	switch e.Text {
	case "fmt.Print", "fmt.Println":
		g.format(e.Line, e.Args, newline)
		g.emit("call void @fmt_print()")
	case "fmt.Sprint", "fmt.Sprintln":
		g.format(e.Line, e.Args, newline)
		return "string", g.op("call ptr @fmt_take()")
	case "io.Write", "io.Writeln":
		if len(e.Args) == 0 {
			fail(e.Line, "%s braucht eine Datei", e.Text)
		}
		file := g.handleArg(e.Args[0], "file")
		g.format(e.Line, e.Args[1:], newline)
		g.emit("call void @fmt_write(ptr %s)", file)
	default:
		fail(e.Line, "%s gibt es nicht", e.Text)
	}
	return "void", ""
}
