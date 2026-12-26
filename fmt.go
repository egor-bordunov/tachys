// Übersetzt die Aufrufe der Bibliothek fmt (Laufzeit: rt/fmt.c).
package main

import (
	"regexp"
	"strings"
)

var placeholder = regexp.MustCompile(`\{(int|float|string|bool)\}`)

func (g *gen) push(t, v string) {
	switch t {
	case "int":
		g.emit("call void @fmt_int(i32 %s)", v)
	case "float":
		g.emit("call void @fmt_float(double %s)", g.op("fpext float %s to double", v))
	case "bool":
		g.emit("call void @fmt_bool(i32 %s)", g.op("zext i1 %s to i32", v))
	case "string":
		g.emit("call void @fmt_str(ptr %s)", v)
	}
}

// fmtCall kennt fmt.Print, fmt.Println und fmt.Sprint.
func (g *gen) fmtCall(e *Expr) (string, string) {
	if e.Text != "fmt.Print" && e.Text != "fmt.Println" && e.Text != "fmt.Sprint" {
		fail(e.Line, "%s gibt es nicht", e.Text)
	}
	args := e.Args
	var format string
	var holes [][]int
	if len(args) > 0 && args[0].Kind == "STRING" {
		format = unquote(args[0])
		holes = placeholder.FindAllStringSubmatchIndex(format, -1)
	}

	// Erst alle Werte berechnen, dann erst in den Puffer schreiben.
	values := args
	if len(holes) > 0 {
		values = args[1:]
		if len(holes) != len(values) {
			fail(e.Line, "%d Platzhalter, aber %d Werte", len(holes), len(values))
		}
	}
	var types, regs []string
	for i, a := range values {
		t, v := g.value(a)
		if len(holes) > 0 {
			if want := format[holes[i][2]:holes[i][3]]; t != want {
				fail(e.Line, "Platzhalter {%s} bekommt %s", want, t)
			}
		}
		types, regs = append(types, t), append(regs, v)
	}

	literal := func(s string) {
		if s != "" {
			g.push("string", g.text(s))
		}
	}
	last := 0
	for i := range types {
		if len(holes) > 0 {
			literal(format[last:holes[i][0]])
			last = holes[i][1]
		} else if i > 0 {
			literal(" ")
		}
		g.push(types[i], regs[i])
	}
	if len(holes) > 0 {
		literal(format[last:])
	}
	if strings.HasSuffix(e.Text, "Println") {
		literal("\n")
	}
	if e.Text == "fmt.Sprint" {
		return "string", g.op("call ptr @fmt_take()")
	}
	g.emit("call void @fmt_print()")
	return "void", ""
}
