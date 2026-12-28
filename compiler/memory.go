// append, Grenzprüfung, malloc und realloc.
package compiler

import (
	"fmt"
	"strings"
)

var (
	unchecked bool     // -fast schaltet die Grenzprüfung ab
	fileNames []string // für Meldungen: Zeile = Datei*fileStep + Zeile
)

const fileStep = 1000000

// check bricht das Programm ab, wenn index nicht in 0..size-1 liegt.
func (g *gen) check(index, size string, line int) {
	if unchecked {
		return
	}
	wide := size
	if strings.HasPrefix(size, "%") {
		wide = g.op("sext i32 %s to i64", size)
	}
	ok, bad := g.name("inside"), g.name("outside")
	g.emit("br i1 %s, label %%%s, label %%%s", g.op("icmp ult i64 %s, %s", index, wide), ok, bad)
	g.label(bad)
	name := ""
	if n := line / fileStep; n < len(fileNames) {
		name = fileNames[n]
	}
	g.emit("call void @tachys_bounds(i64 %s, i64 %s, i32 %d, ptr %s)", index, wide, line%fileStep, g.text(name))
	g.emit("unreachable")
	g.label(ok)
}

func sizeOf(llvm string) string {
	return "ptrtoint (ptr getelementptr (" + llvm + ", ptr null, i32 1) to i64)"
}

func (g *gen) findGrowing(f *Func) {
	g.growing = map[string]bool{}
	walk(f.Body, func(*Stmt) {}, func(e *Expr) {
		if e.Kind == "CALL" && e.Text == "append" && len(e.Args) > 0 {
			g.growing[e.Args[0].Text] = true
		}
	})
}

// growable legt Adresse, Länge und Platz eines Arrays in Variablen ab.
func (g *gen) growable(v variable) variable {
	data := g.name("%data")
	fmt.Fprintf(&g.allocas, "  %s = alloca ptr\n", data)
	v.data, v.count, v.room = data, g.alloca("int"), g.alloca("int")
	g.emit("store ptr %s, ptr %s", v.ptr, v.data)
	g.emit("store i32 %s, ptr %s", v.size, v.count)
	g.emit("store i32 %s, ptr %s", v.size, v.room)
	// Statt des alten Zeigers wird am Blockende der aktuelle freigegeben.
	own := g.owned[len(g.owned)-1]
	own[len(own)-1] = "call void @tachys_free_slot(ptr " + data + ")"
	return v
}

func (g *gen) appendCall(e *Expr) (string, string) {
	if len(e.Args) != 2 || e.Args[0].Kind != "IDENT" {
		fail(e.Line, "append braucht ein Array und einen Wert")
	}
	name := e.Args[0].Text
	var v variable
	for i := len(g.scopes) - 1; i >= 0 && v.typ == ""; i-- {
		v = g.scopes[i][name]
	}
	if v.data == "" {
		fail(e.Line, "append geht nur bei einem Array, das in dieser Funktion angelegt wurde")
	}
	if v.constant {
		fail(e.Line, "%s ist const", name)
	}
	elem := strings.TrimSuffix(v.typ, "[]")
	t, x := g.typed(e.Args[1], elem)
	if t != elem {
		fail(e.Line, "%s nimmt %s, nicht %s", name, elem, t)
	}
	at := g.op("call ptr @%s(ptr %s, ptr %s, ptr %s, i64 %s)", strings.Replace(allocator(llType[elem]), "calloc", "append", 1), v.data, v.count, v.room, sizeOf(llType[elem]))
	g.emit("store %s %s, ptr %s", llType[t], x, at)
	return "void", ""
}

func (g *gen) malloc(e *Expr) (string, string) {
	t := e.Text + "*"
	g.register(t, e.Line)
	nt, n := g.value(e.Args[0])
	if nt != "int" {
		fail(e.Line, "die Anzahl muss int sein")
	}
	wide := g.op("sext i32 %s to i64", n)
	return t, g.op("call ptr @%s(i64 %s, i64 %s)", allocator(llType[e.Text]), wide, sizeOf(llType[e.Text]))
}

func (g *gen) reallocCall(e *Expr) (string, string) {
	if len(e.Args) != 2 {
		fail(e.Line, "realloc braucht einen Zeiger und eine Anzahl")
	}
	t, p := g.value(e.Args[0])
	nt, n := g.value(e.Args[1])
	if !isPointer(t) || nt != "int" {
		fail(e.Line, "realloc braucht einen Zeiger und eine Anzahl")
	}
	elem := strings.TrimSuffix(t, "*")
	bytes := g.op("mul i64 %s, %s", g.op("sext i32 %s to i64", n), sizeOf(llType[elem]))
	return t, g.op("call ptr @tachys_realloc(ptr %s, i64 %s)", p, bytes)
}
