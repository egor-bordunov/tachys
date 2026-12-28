// Speichersicherheit: Laufzeitprüfungen, unsafe und Variablen, deren Adresse bleibt.
package compiler

import (
	"fmt"
	"strings"
)

// guard bricht mit einer Meldung ab, wenn die Bedingung nicht gilt.
func (g *gen) guard(cond, message string, line int) {
	ok, bad := g.name("safe"), g.name("trap")
	g.emit("br i1 %s, label %%%s, label %%%s", cond, ok, bad)
	g.label(bad)
	file := ""
	if n := line / fileStep; n < len(fileNames) {
		file = fileNames[n]
	}
	g.emit("call void @tachys_trap(ptr %s, ptr %s, i32 %d)", g.text(message), g.text(file), line%fileStep)
	g.emit("unreachable")
	g.label(ok)
}

func (g *gen) notNull(p string, line int) string {
	if !unchecked {
		g.guard(g.op("icmp ne ptr %s, null", p), "Zugriff über einen null-Zeiger", line)
	}
	return p
}

// divisor verhindert Division durch 0 und den Überlauf bei kleinste Zahl / -1.
func (g *gen) divisor(t, a, b string, line int) string {
	ll := llType[t]
	constant := !strings.HasPrefix(b, "%")
	if !constant && !unchecked {
		g.guard(g.op("icmp ne %s %s, 0", ll, b), "Division durch 0", line)
	}
	if isUint(t) || constant && b != "-1" {
		return b
	}
	smallest := fmt.Sprintf("-%d", uint64(1)<<(intBits[t]-1))
	overflow := g.op("and i1 %s, %s", g.op("icmp eq %s %s, %s", ll, a, smallest), g.op("icmp eq %s %s, -1", ll, b))
	return g.op("select i1 %s, %s 1, %s %s", overflow, ll, ll, b)
}

// saturate wandelt float in Ganzzahl; zu große Werte werden gekappt statt undefiniert.
func (g *gen) saturate(from, to, v string) string {
	op := "fptosi"
	if isUint(to) || to == "char" {
		op = "fptoui"
	}
	suffix := "f32"
	if from == "float:64" {
		suffix = "f64"
	}
	return g.op("call %s @llvm.%s.sat.%s.%s(%s %s)", llType[to], op, llType[to], suffix, llType[from], v)
}

func saturateDeclarations() string {
	var b strings.Builder
	for _, op := range []string{"fptosi", "fptoui"} {
		for _, i := range []string{"i8", "i16", "i32", "i64"} {
			fmt.Fprintf(&b, "declare %s @llvm.%s.sat.%s.f32(float)\ndeclare %s @llvm.%s.sat.%s.f64(double)\n", i, op, i, i, op, i)
		}
	}
	return b.String()
}

// findEscaping: Variablen, deren Adresse genommen wird, kommen auf den Heap.
// So bleibt jeder Zeiger gültig, auch nach dem Ende der Funktion.
func (g *gen) findEscaping(f *Func) {
	g.escaping = map[string]bool{}
	walk(f.Body, func(*Stmt) {}, func(e *Expr) {
		switch {
		case e.Kind == "UNARY" && e.Text == "&":
			g.escaping[root(e.Args[0])] = true
		case e.Kind == "METHOD":
			g.escaping[root(e.Args[0])] = true
		}
	})
}

// home liefert den Speicherplatz für eine Variable.
func (g *gen) home(name, t string) string {
	if !g.escaping[name] {
		return g.alloca(t)
	}
	return g.op("call ptr @tachys_calloc(i64 1, i64 %s)", sizeOf(llType[t]))
}
