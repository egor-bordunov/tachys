// Tachys-Compiler. Start: go run . hallo.ty
package main

import (
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

//go:embed rt/*.c rt/*.h
var runtime embed.FS

// gcFlags sucht den Boehm-Collector (bdw-gc). Leer heißt: nicht installiert.
func gcFlags(dir string) []string {
	probe := filepath.Join(dir, "probe.c")
	code := "#define GC_THREADS\n#include <gc.h>\nint main(void) { GC_INIT(); return 0; }\n"
	if os.WriteFile(probe, []byte(code), 0644) != nil {
		return nil
	}
	candidates := [][]string{{}}
	if prefix, err := exec.Command("brew", "--prefix", "bdw-gc").Output(); err == nil {
		p := strings.TrimSpace(string(prefix))
		candidates = append(candidates, []string{"-I" + p + "/include", "-L" + p + "/lib"})
	}
	for _, c := range candidates {
		flags := append([]string{"-DTACHYS_GC"}, append(c, "-lgc")...)
		args := append([]string{probe, "-pthread", "-o", filepath.Join(dir, "probe")}, flags...)
		if exec.Command("clang", args...).Run() == nil {
			return flags
		}
	}
	return nil
}

// lexAll liest alle Dateien und fügt sie zu einem Programm zusammen.
func lexAll(files []string) ([]Token, error) {
	head := []Token{{"KEYWORD", "package", 1}, {"IDENT", "main", 1}, {"END", "", 1}}
	var body []Token
	for n, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		toks, err := Lex(string(src))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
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
		skip()
		if toks[i].Text != "package" || toks[i+1].Text != "main" {
			return nil, fmt.Errorf("%s: die Datei muss mit package main beginnen", file)
		}
		i += 2
		for skip(); toks[i].Text == "import"; skip() {
			head = append(head, toks[i], toks[i+1], Token{"END", "", toks[i].Line})
			i += 2
		}
		body = append(body, toks[i:len(toks)-1]...)
		body = append(body, Token{"END", "", toks[len(toks)-1].Line})
	}
	return append(append(head, body...), Token{"EOF", "", len(files) * fileStep}), nil
}

var errorLine = regexp.MustCompile(`Zeile (\d+)`)

// explain ergänzt eine Meldung um Dateiname und die betroffene Codezeile.
func explain(err error, files []string) string {
	msg := err.Error()
	m := errorLine.FindStringSubmatch(msg)
	if m == nil {
		return msg
	}
	n, _ := strconv.Atoi(m[1])
	file, line := n/fileStep, n%fileStep
	if file >= len(files) {
		return msg
	}
	msg = strings.Replace(msg, m[0], fmt.Sprintf("Zeile %d", line), 1)
	if strings.HasPrefix(msg, "Zeile") {
		msg = files[file] + ", " + msg
	}
	src, readErr := os.ReadFile(files[file])
	lines := strings.Split(string(src), "\n")
	if readErr != nil || line < 1 || line > len(lines) {
		return msg
	}
	return fmt.Sprintf("%s\n\n  %4d | %s\n", msg, line, lines[line-1])
}

func build(files []string) error {
	file := files[0]
	fileNames = files
	toks, err := lexAll(files)
	if err != nil {
		return err
	}
	funcs, err := Parse(toks)
	if err != nil {
		return err
	}
	ir, err := Generate(funcs)
	if err != nil {
		return err
	}
	out := strings.TrimSuffix(file, ".ty")
	if out == file {
		return fmt.Errorf("die Datei muss auf .ty enden")
	}
	if err := os.WriteFile(out+".ll", []byte(ir), 0644); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "tachys-rt")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	args := []string{"-O3", "-march=native", "-Wno-override-module", out + ".ll", "-pthread", "-o", out}
	for _, name := range []string{"par.c", "fmt.c", "map.c", "io.c", "strings.c", "mem.c", "mem.h", "case.h"} {
		code, err := runtime.ReadFile("rt/" + name)
		if err != nil {
			return err
		}
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, code, 0644); err != nil {
			return err
		}
		if strings.HasSuffix(name, ".c") {
			args = append(args, path)
		}
	}
	if flags := gcFlags(dir); flags != nil {
		args = append(args, flags...)
	} else {
		fmt.Println("Hinweis: bdw-gc fehlt, Strings werden nicht freigegeben (macOS: brew install bdw-gc)")
	}
	cmd := exec.Command("clang", args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

func main() {
	files := os.Args[1:]
	if len(files) > 0 && files[0] == "-fast" {
		unchecked, files = true, files[1:]
	}
	if len(files) == 0 {
		fmt.Println("Benutzung: go run . [-fast] datei.ty [weitere.ty ...]")
		os.Exit(1)
	}
	if err := build(files); err != nil {
		fmt.Println("Fehler:", explain(err, files))
		os.Exit(1)
	}
}
