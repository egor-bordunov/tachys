// bool[n] als Bitfeld: 1 Bit statt 1 Byte, also 8-mal weniger Speicher und
// viel besser für den Cache. Das geht nur, wenn niemand die Adresse eines
// Elements braucht: das Array wird nur mit a[i] und len(a) benutzt.
package compiler

// findBitsets liefert die Namen der Arrays, die gepackt werden dürfen.
func findBitsets(f *Func) map[string]bool {
	declared := map[string]int{}
	found := map[string]bool{}
	banned := map[string]bool{}
	for _, p := range f.Params {
		banned[p.Name] = true
	}
	lengthOf := map[*Expr]bool{}
	walk(f.Body, func(s *Stmt) {
		switch {
		case s.Kind == "DECL":
			declared[s.Name]++
			if s.Type == "bool[]" && s.Size != nil && s.Value == nil {
				found[s.Name] = true
			}
		case s.Kind == "ASSIGN" && (s.Index == nil || s.Op != "=" || s.Path != nil || s.Deref):
			banned[s.Name] = true
		}
		if s.Par { // Threads dürfen sich kein Speicherwort teilen
			walk([]*Stmt{s}, func(t *Stmt) {
				if t.Kind == "ASSIGN" {
					banned[t.Name] = true
				}
			}, func(e *Expr) {
				if e.Kind == "IDENT" || e.Kind == "INDEX" {
					banned[e.Text] = true
				}
			})
		}
	}, func(e *Expr) {
		switch {
		case e.Kind == "CALL" && e.Text == "len" && len(e.Args) == 1:
			lengthOf[e.Args[0]] = true // walk besucht den Aufruf vor dem Argument
		case e.Kind == "IDENT" && !lengthOf[e]:
			banned[e.Text] = true
		}
	})
	for name := range found {
		if banned[name] || declared[name] != 1 {
			delete(found, name)
		}
	}
	return found
}

func (g *gen) declareBitset(s *Stmt) variable {
	t, n := g.value(s.Size)
	if t != "int" {
		fail(s.Line, "die Größe muss int sein")
	}
	if !unchecked {
		g.guard(g.op("icmp sge i32 %s, 0", n), "negative Array-Größe", s.Line)
	}
	words := g.op("lshr i64 %s, 6", g.op("add i64 %s, 63", g.op("sext i32 %s to i64", n)))
	data := g.op("call ptr @tachys_calloc_atomic(i64 %s, i64 8)", words)
	return variable{typ: "bool[]", ptr: data, size: n, constant: s.Const, bits: true}
}

// bit liefert das 64-Bit-Wort und die Stelle darin, die zu a[index] gehören.
func (g *gen) bit(v variable, index *Expr, line int) (string, string) {
	t, i := g.value(index)
	if !isInt(t) {
		fail(line, "Index muss int sein")
	}
	wide := i
	if intBits[t] != 64 {
		wide = g.extend(t, i, "i64")
	}
	g.check(wide, v.size, line)
	word := g.op("getelementptr inbounds i64, ptr %s, i64 %s", v.ptr, g.op("lshr i64 %s, 6", wide))
	return word, g.op("and i64 %s, 63", wide)
}

func (g *gen) readBit(v variable, index *Expr, line int) (string, string) {
	word, at := g.bit(v, index, line)
	shifted := g.op("lshr i64 %s, %s", g.op("load i64, ptr %s", word), at)
	return "bool", g.op("trunc i64 %s to i1", shifted)
}

func (g *gen) writeBit(v variable, s *Stmt) {
	if v.constant {
		fail(s.Line, "%s ist const", s.Name)
	}
	t, x := g.value(s.Value)
	if t != "bool" {
		fail(s.Line, "%s nimmt bool, nicht %s", s.Name, t)
	}
	word, at := g.bit(v, s.Index, s.Line)
	old := g.op("load i64, ptr %s", word)
	mask := g.op("shl i64 1, %s", at)
	set := g.op("or i64 %s, %s", old, mask)
	clear := g.op("and i64 %s, %s", old, g.op("xor i64 %s, -1", mask))
	g.emit("store i64 %s, ptr %s", g.op("select i1 %s, i64 %s, i64 %s", x, set, clear), word)
}
