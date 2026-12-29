// Eigene Packages: import "mathe" lädt alle .ty-Dateien aus dem Ordner mathe.
package compiler

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

type loader struct {
	files    []string
	imports  []Token
	body     []Token
	seen     map[string]bool
	packages map[string]bool
	root     string
}

// file liest eine Datei und hängt ihren Inhalt an. pkg ist leer für package main.
func (l *loader) file(path, pkg string) ([]Token, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	n := len(l.files)
	l.files = append(l.files, path)
	toks, err := Lex(string(src))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if toks[len(toks)-1].Line >= fileStep {
		return nil, fmt.Errorf("%s: mehr als %d Zeilen in einer Datei gehen nicht", path, fileStep)
	}
	for i := range toks {
		toks[i].Line += n * fileStep
	}
	i := 0
	skip := func() {
		for toks[i].Kind == "END" {
			i++
		}
	}
	name := pkg
	if name == "" {
		name = "main"
	}
	at := func(k int) Token {
		if k < len(toks) {
			return toks[k]
		}
		return toks[len(toks)-1] // EOF
	}
	skip()
	if at(i).Text != "package" || at(i+1).Text != name {
		return nil, fmt.Errorf("%s: die Datei muss mit package %s beginnen", path, name)
	}
	i += 2
	for skip(); toks[i].Text == "import"; skip() {
		imp := at(i + 1)
		if imp.Kind != "STRING" || len(imp.Text) < 3 {
			return nil, fmt.Errorf("%s: nach import kommt ein Name in Anführungszeichen", path)
		}
		if headers[strings.Trim(imp.Text, `"`)] {
			l.imports = append(l.imports, toks[i], imp, Token{"END", "", imp.Line})
		} else if err := l.load(strings.Trim(imp.Text, `"`)); err != nil {
			return nil, err
		}
		i += 2
	}
	rest := append([]Token{}, toks[min(i, len(toks)-1):len(toks)-1]...)
	return append(rest, Token{"END", "", toks[len(toks)-1].Line}), nil
}

func (l *loader) load(pkg string) error {
	if l.seen[pkg] {
		return nil
	}
	l.seen[pkg], l.packages[pkg] = true, true
	paths, _ := filepath.Glob(filepath.Join(l.root, pkg, "*.ty"))
	if len(paths) == 0 {
		return fmt.Errorf("Package %q: im Ordner %s gibt es keine .ty-Dateien", pkg, filepath.Join(l.root, pkg))
	}
	var all []Token
	for _, path := range paths {
		toks, err := l.file(path, pkg)
		if err != nil {
			return err
		}
		all = append(all, toks...)
	}
	// Alle Funktionen des Packages bekommen den Namen davor: mathe.Add
	names := functionNames(all)
	for i := range all {
		if all[i].Kind == "IDENT" && names[all[i].Text] && i+1 < len(all) && all[i+1].Text == "(" && (i == 0 || all[i-1].Text != ".") {
			all[i].Text = pkg + "." + all[i].Text
		}
	}
	l.body = append(l.body, all...)
	return nil
}

// functionNames findet die Funktionen (ohne Methoden) auf oberster Ebene.
func functionNames(toks []Token) map[string]bool {
	names := map[string]bool{}
	depth, parens := 0, 0
	for i, t := range toks {
		switch t.Text {
		case "{":
			depth++
		case "}":
			depth--
		case "(":
			parens++
		case ")":
			parens--
		}
		if depth != 0 || parens != 0 || t.Kind != "IDENT" || i == 0 || i+1 >= len(toks) || toks[i+1].Text != "(" {
			continue
		}
		if toks[i-1].Text == ")" { // (T name) ist ein Empfänger, (int, string) sind Rückgaben
			comma := false
			for j := i - 2; j >= 0 && toks[j].Text != "("; j-- {
				comma = comma || toks[j].Text == ","
			}
			if !comma {
				continue
			}
		}
		names[t.Text] = true
	}
	return names
}

// qualify fügt mathe . Add zu einem Namen zusammen.
func (l *loader) qualify(toks []Token) ([]Token, error) {
	var out []Token
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if t.Kind == "IDENT" && l.packages[t.Text] && i+3 < len(toks) && toks[i+1].Text == "." && toks[i+3].Text == "(" {
			name := toks[i+2].Text
			if !unicode.IsUpper([]rune(name)[0]) {
				return nil, fmt.Errorf("Zeile %d: %s.%s ist privat, öffentliche Namen beginnen groß", t.Line, t.Text, name)
			}
			t.Text, i = t.Text+"."+name, i+2
		}
		out = append(out, t)
	}
	return out, nil
}

// lexAll liest alle Dateien und Packages und fügt sie zu einem Programm zusammen.
func lexAll(files []string) ([]Token, []string, error) {
	l := &loader{seen: map[string]bool{}, packages: map[string]bool{}, root: filepath.Dir(files[0])}
	var main []Token
	for _, path := range files {
		toks, err := l.file(path, "")
		if err != nil {
			return nil, l.files, err
		}
		main = append(main, toks...)
	}
	body, err := l.qualify(append(l.body, main...))
	if err != nil {
		return nil, l.files, err
	}
	head := []Token{{"KEYWORD", "package", 1}, {"IDENT", "main", 1}, {"END", "", 1}}
	head = append(head, l.imports...)
	return append(append(head, body...), Token{"EOF", "", len(l.files) * fileStep}), l.files, nil
}
