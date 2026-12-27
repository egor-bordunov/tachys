// Liest die Header-Dateien in lib/. Jede Zeile ist eine Konstante oder eine
// Funktion mit ihrem Namen in der C-Laufzeit:
//
//	float:64 Sqrt(float:64 x) = "sqrt"
package compiler

import (
	"embed"
	"math"
	"path"
	"regexp"
	"strconv"
	"strings"
)

//go:embed lib/*.th
var headerFiles embed.FS

var (
	headers   = map[string]bool{}  // Namen der Bibliotheken
	constants = map[string]*Expr{} // math.Pi und so weiter
)

var (
	funcLine  = regexp.MustCompile(`^(\S+) (\w+)\((.*)\) = "(\w+)"$`)
	constLine = regexp.MustCompile(`^const (\w+) = (\S+)$`)
)

func init() {
	files, err := headerFiles.ReadDir("lib")
	if err != nil {
		panic(err)
	}
	for _, file := range files {
		ns := strings.TrimSuffix(file.Name(), ".th")
		src, err := headerFiles.ReadFile(path.Join("lib", file.Name()))
		if err != nil {
			panic(err)
		}
		headers[ns] = true
		for _, line := range strings.Split(string(src), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "//") {
				continue
			}
			if m := constLine.FindStringSubmatch(line); m != nil {
				kind := "INT"
				if strings.Contains(m[2], ".") {
					kind = "FLOAT"
				}
				c := &Expr{Kind: kind, Text: m[2]}
				if t := bigType(kind, m[2]); t != "" {
					c = &Expr{Kind: "BIG", Text: m[2], Args: []*Expr{{Kind: "TYPE", Text: t}}}
				}
				constants[ns+"."+m[1]] = c
				continue
			}
			m := funcLine.FindStringSubmatch(line)
			if m == nil {
				panic(file.Name() + ": unverständliche Zeile: " + line)
			}
			f := libFunc{c: m[4], ret: m[1], params: []string{}}
			if m[3] != "" {
				for _, p := range strings.Split(m[3], ", ") {
					f.params = append(f.params, p[:strings.LastIndexByte(p, ' ')])
				}
			}
			library[ns+"."+m[2]] = f
		}
	}
}

// bigType: Zahlen, die nicht in int passen, bringen ihren Typ selbst mit.
func bigType(kind, text string) string {
	if kind != "INT" {
		return ""
	}
	if _, err := strconv.ParseInt(text, 10, 32); err == nil {
		return ""
	}
	if n, err := strconv.ParseInt(text, 10, 64); err == nil {
		if n > 0 && n <= math.MaxUint32 {
			return "uint"
		}
		return "int:64"
	}
	return "uint:64"
}
