// Vom Quelltext zum fertigen Programm: übersetzen, dann clang aufrufen.
package compiler

import (
	"embed"
	"errors"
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
	toks, names, err := lexAll(files)
	fileNames = names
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
	args := []string{"-O3", "-march=native", "-Wno-override-module", out + ".ll", "-pthread", "-lm", "-o", out}
	for _, name := range []string{"par.c", "fmt.c", "map.c", "io.c", "strings.c", "mem.c", "mem.h", "case.h", "math.c", "os.c", "stdlib.c"} {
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

// Build baut aus den Dateien ein Programm neben der ersten Datei.
// fast schaltet die Grenzprüfung ab. Die Fehlermeldung nennt Datei und Zeile.
func Build(files []string, fast bool) error {
	unchecked = fast
	if err := build(files); err != nil {
		return errors.New(explain(err, fileNames))
	}
	return nil
}
