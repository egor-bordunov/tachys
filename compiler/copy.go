// copy und fill: was in C memcpy, memmove und memset machen.
package compiler

import "strings"

func (g *gen) memory(e *Expr) (string, string) {
	if len(e.Args) != 2 || e.Args[0].Kind != "IDENT" {
		fail(e.Line, "%s braucht ein Array und einen zweiten Wert", e.Text)
	}
	dst := g.array(e.Args[0].Text, e.Line)
	if dst.constant {
		fail(e.Line, "%s ist const", e.Args[0].Text)
	}
	elem := strings.TrimSuffix(dst.typ, "[]")
	if e.Text == "fill" {
		t, v := g.typed(e.Args[1], elem)
		if t != elem {
			fail(e.Line, "fill erwartet %s, nicht %s", elem, t)
		}
		i := g.alloca("int")
		head, body, done := g.name("head"), g.name("body"), g.name("done")
		g.emit("store i32 0, ptr %s", i)
		g.emit("br label %%%s", head)
		g.label(head)
		n := g.op("load i32, ptr %s", i)
		g.emit("br i1 %s, label %%%s, label %%%s", g.op("icmp slt i32 %s, %s", n, dst.size), body, done)
		g.label(body)
		g.emit("store %s %s, ptr %s", llType[elem], v, g.op("getelementptr %s, ptr %s, i32 %s", llType[elem], dst.ptr, n))
		g.emit("store i32 %s, ptr %s", g.op("add i32 %s, 1", n), i)
		g.emit("br label %%%s", head)
		g.label(done)
		return "void", ""
	}
	if e.Args[1].Kind != "IDENT" {
		fail(e.Line, "copy braucht zwei Arrays")
	}
	src := g.array(e.Args[1].Text, e.Line)
	if src.typ != dst.typ {
		fail(e.Line, "copy von %s nach %s geht nicht", src.typ, dst.typ)
	}
	less := g.op("icmp slt i32 %s, %s", dst.size, src.size)
	count := g.op("select i1 %s, i32 %s, i32 %s", less, dst.size, src.size)
	one := "ptrtoint (ptr getelementptr (" + llType[elem] + ", ptr null, i32 1) to i64)"
	bytes := g.op("mul i64 %s, %s", g.op("sext i32 %s to i64", count), one)
	g.op("call ptr @memmove(ptr %s, ptr %s, i64 %s)", dst.ptr, src.ptr, bytes)
	return "int", count
}
