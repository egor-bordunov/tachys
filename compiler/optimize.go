// Optimierungen, die clang nicht selbst sehen kann.
package compiler

// peek liest eine Variable, ohne Code zu erzeugen.
func (g *gen) peek(name string) variable {
	for i := len(g.scopes) - 1; i >= 0; i-- {
		if v, ok := g.scopes[i][name]; ok {
			return v
		}
	}
	return variable{}
}

// leftmost findet in s + a + b das s und liefert den Rest (a + b).
func leftmost(e *Expr, name string) (*Expr, bool) {
	if e == nil || e.Kind != "BINARY" || e.Text != "+" {
		return nil, false
	}
	if l := e.Args[0]; l.Kind == "IDENT" && l.Text == name {
		return e.Args[1], true
	}
	rest, ok := leftmost(e.Args[0], name)
	if !ok {
		return nil, false
	}
	return &Expr{Kind: "BINARY", Text: "+", Args: []*Expr{rest, e.Args[1]}, Line: e.Line}, true
}

// appended findet Strings, an die eine Schleife nur anhängt. Sie werden während
// der Schleife in einem Builder gesammelt: s += x kostet dann nicht jedes Mal
// eine Kopie des ganzen Strings.
func (g *gen) appended(loop *Stmt) []string {
	if g.hasDefer {
		return nil // defer könnte den String mitten in der Schleife lesen
	}
	list := append([]*Stmt{loop.Post}, loop.Body...)
	var names []string
	seen := map[string]bool{}
	walk(list, func(s *Stmt) {
		if s.Kind != "ASSIGN" || seen[s.Name] || g.building[s.Name] != "" || g.escaping[s.Name] {
			return
		}
		seen[s.Name] = true
		v := g.peek(s.Name)
		if _, global := g.global[s.Name]; v.typ != "string" || v.constant || v.size != "" || global && g.global[s.Name].ptr == v.ptr {
			return
		}
		names = append(names, s.Name)
	}, func(*Expr) {})
	var out []string
	for _, name := range names {
		only := true
		mentions := func(e *Expr) {
			if (e.Kind == "IDENT" || e.Kind == "INDEX" || e.Kind == "CALL") && e.Text == name {
				only = false
			}
		}
		walk(list, func(s *Stmt) {
			if s.Path != nil || s.Kind == "DECL" && s.Name == name {
				only = false
			}
			if s.Kind != "ASSIGN" || s.Name != name {
				return
			}
			if rest, ok := leftmost(s.Value, name); ok && s.Op == "=" && s.Index == nil {
				s.Op, s.Value = "+=", rest // s = s + x ist s += x
			}
			if s.Op != "+=" || s.Index != nil || s.Deref {
				only = false
			}
		}, mentions)
		if loop.Value != nil {
			walk([]*Stmt{{Value: loop.Value}}, func(*Stmt) {}, mentions)
		}
		if only {
			out = append(out, name)
		}
	}
	return out
}

// structArrays: greift die Funktion auf Felder von structs in Arrays zu (t[i].x)?
// Dort wählt LLVM auf x86 mit AVX-512 sonst langsame Gather/Scatter-Befehle.
// Mit 128 Bit breiten Vektoren ist die Schleife so schnell wie in C.
func structArrays(f *Func) bool {
	found := false
	walk(f.Body, func(s *Stmt) {
		if s.Kind == "ASSIGN" && s.Index != nil && s.Path != nil {
			found = true
		}
	}, func(e *Expr) {
		if e.Kind == "FIELD" && e.Args[0].Kind == "INDEX" {
			found = true
		}
	})
	return found
}
