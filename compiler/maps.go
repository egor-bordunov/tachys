// map[K]V
package compiler

import "strings"

func isMap(t string) bool { return strings.HasPrefix(t, "map[") }

func mapTypes(t string) (string, string) {
	i := strings.IndexByte(t, ']')
	return t[4:i], t[i+1:]
}

// mapType liest den Rest von map[K]V.
func (p *parser) mapType() string {
	p.expect("[")
	k := p.next()
	key := p.base(k)
	p.expect("]")
	v := p.next()
	if !p.isType(k.Text) || !p.isType(v.Text) {
		fail(v.Line, "so sieht eine map aus: map[string]int")
	}
	value, size := p.typ(p.base(v))
	if size != nil || strings.HasSuffix(value, "]") || isHandle(value) || isFunc(value) {
		fail(v.Line, "%s geht nicht als Wert einer map", value)
	}
	return "map[" + key + "]" + value
}

func (g *gen) registerMap(t string, line int) {
	k, v := mapTypes(t)
	g.register(k, line)
	g.register(v, line)
	if k != "string" && k != "bool" && k != "char" && !isInt(k) && !g.enums[k] {
		fail(line, "%s geht nicht als Schlüssel einer map", k)
	}
	llType[t] = "ptr"
}

// keyPtr legt den Schlüssel in den Speicher, die Laufzeit bekommt seine Adresse.
func (g *gen) keyPtr(m variable, e *Expr) string {
	k, _ := mapTypes(m.typ)
	t, v := g.typed(e, k)
	if t != k {
		fail(e.Line, "der Schlüssel muss %s sein, nicht %s", k, t)
	}
	p := g.alloca(k)
	g.emit("store %s %s, ptr %s", llType[k], v, p)
	return p
}

// mapGet liefert den Wert oder den Startwert, wenn der Schlüssel fehlt.
func (g *gen) mapGet(m variable, key string) (string, string) {
	_, vt := mapTypes(m.typ)
	zero := g.alloca(vt)
	g.emit("store %s %s, ptr %s", llType[vt], g.zero(vt), zero)
	found := g.op("call ptr @map_find(ptr %s, ptr %s)", m.ptr, key)
	at := g.op("select i1 %s, ptr %s, ptr %s", g.op("icmp eq ptr %s, null", found), zero, found)
	return vt, g.op("load %s, ptr %s", llType[vt], at)
}

func (g *gen) mapSet(m variable, key string, e *Expr, t, v string, line int) {
	_, vt := mapTypes(m.typ)
	if t != vt {
		fail(line, "der Wert muss %s sein, nicht %s", vt, t)
	}
	slot := g.op("call ptr @map_insert(ptr %s, ptr %s)", m.ptr, key)
	g.emit("store %s %s, ptr %s", llType[vt], v, slot)
}

func (g *gen) declareMap(s *Stmt) variable {
	k, v := mapTypes(s.Type)
	text := 0
	if k == "string" {
		text = 1
	}
	var m variable
	if s.Value != nil && s.Value.Kind == "RECV" {
		t, v := g.value(s.Value)
		if t != s.Type {
			fail(s.Line, "%s ist %s, der Channel liefert %s", s.Name, s.Type, t)
		}
		return variable{typ: t, ptr: v, constant: s.Const}
	}
	if s.Value != nil && s.Value.Kind == "CALL" {
		fail(s.Line, `eine map beginnt mit {} oder {"a": 1}`)
	}
	ptr := g.op("call ptr @map_new(i64 %s, i64 %s, i32 %d)", sizeOf(llType[k]), sizeOf(llType[v]), text)
	m = variable{typ: s.Type, ptr: ptr, constant: s.Const}
	if x := s.Value; x != nil {
		if x.Kind != "LIST" || x.Text != "map" && len(x.Args) > 0 {
			fail(s.Line, `eine map beginnt mit {} oder {"a": 1}`)
		}
		for i := 0; i < len(x.Args); i += 2 {
			key := g.keyPtr(m, x.Args[i])
			t, val := g.typed(x.Args[i+1], v)
			g.mapSet(m, key, x.Args[i+1], t, val, s.Line)
		}
	}
	g.own("call void @map_free(ptr %s)", ptr)
	return m
}

// mapAssign: m[k] = v, m[k] += v, m[k]++
func (g *gen) mapAssign(s *Stmt, m variable) {
	if s.Index == nil {
		fail(s.Line, "eine map kann man nicht neu zuweisen")
	}
	_, vt := mapTypes(m.typ)
	key := g.keyPtr(m, s.Index)
	var t, v string
	if s.Op == "=" {
		t, v = g.typed(s.Value, vt)
	} else {
		t, v = vt, "1"
		if s.Value != nil {
			t, v = g.typed(s.Value, vt)
		} else if isFloat(vt) {
			v = "1.0"
		} else if !isInt(vt) {
			fail(s.Line, "%s geht nicht mit %s", s.Op, vt)
		}
		if t != vt {
			fail(s.Line, "%s zwischen %s und %s", s.Op, vt, t)
		}
		if vt != "string" { // nur einmal suchen: ein neuer Platz ist schon 0
			slot := g.op("call ptr @map_insert(ptr %s, ptr %s)", m.ptr, key)
			old := g.op("load %s, ptr %s", llType[vt], slot)
			_, v = g.binary(s.Op[:len(s.Op)-1], vt, old, v, s.Line)
			g.emit("store %s %s, ptr %s", llType[vt], v, slot)
			return
		}
		_, old := g.mapGet(m, key)
		t, v = g.binary(s.Op[:len(s.Op)-1], vt, old, v, s.Line)
	}
	g.mapSet(m, key, s.Value, t, v, s.Line)
}
