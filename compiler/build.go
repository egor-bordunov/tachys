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
	"runtime"
	"strconv"
	"strings"
)

//go:embed rt/*.c rt/*.h
var runtimeFiles embed.FS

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

// targetOf fragt clang, für welche CPU -march=native baut.
func targetOf(dir string) string {
	src := filepath.Join(dir, "cpu.c")
	if os.WriteFile(src, []byte("void f(void) {}\n"), 0644) != nil {
		return ""
	}
	out, err := exec.Command("clang", "-O3", "-march=native", "-S", "-emit-llvm", "-o", "-", src).Output()
	if err != nil {
		return ""
	}
	var attrs string
	for _, name := range []string{"target-cpu", "tune-cpu", "target-features", "frame-pointer", "prefer-vector-width"} {
		if m := regexp.MustCompile(`"` + name + `"="[^"]*"`).Find(out); m != nil {
			attrs += string(m) + " "
		}
	}
	return attrs
}

func build(files []string, opt Options) (string, error) {
	file := files[0]
	out := strings.TrimSuffix(file, ".ty")
	if out == file {
		return "", fmt.Errorf("die Datei muss auf .ty enden")
	}
	cfg, err := findConfig(file)
	if err != nil {
		return "", err
	}
	unchecked = opt.Fast || cfg.checksOff
	dir, err := os.MkdirTemp("", "tachys")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	if _, err := exec.LookPath("clang"); err != nil {
		return "", fmt.Errorf("clang fehlt (macOS: xcode-select --install, Linux: apt install clang)")
	}
	targetAttrs = targetOf(dir)
	toks, names, err := lexAll(files)
	fileNames = names
	if err != nil {
		return "", err
	}
	prog, err := Parse(toks)
	if err != nil {
		return "", err
	}
	ir, err := Generate(prog)
	if err != nil {
		return "", err
	}
	ll := filepath.Join(dir, "program.ll")
	if opt.KeepIR {
		ll = out + ".ll"
	}
	if err := os.WriteFile(ll, []byte(ir), 0644); err != nil {
		return "", err
	}
	args := []string{"-O3", "-march=native", "-Wno-override-module", ll, "-pthread", "-lm", "-o", out}
	entries, err := runtimeFiles.ReadDir("rt")
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		code, err := runtimeFiles.ReadFile("rt/" + e.Name())
		if err != nil {
			return "", err
		}
		path := filepath.Join(dir, e.Name())
		if err := os.WriteFile(path, code, 0644); err != nil {
			return "", err
		}
		if strings.HasSuffix(path, ".c") {
			args = append(args, path)
		}
	}
	flags := gcFlags(dir)
	if flags == nil {
		return "", fmt.Errorf("der Garbage Collector fehlt (macOS: brew install bdw-gc, Linux: apt install libgc-dev)")
	}
	args = append(append(args, flags...), cfg.defines()...)
	// -flto erlaubt clang, Laufzeit und Programm zusammen zu optimieren.
	if exec.Command("clang", append(args, "-flto")...).Run() == nil {
		return out, nil
	}
	msg, err := exec.Command("clang", args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("interner Fehler im Compiler, bitte melden. clang sagt:\n%s", msg)
	}
	return out, nil
}

type Options struct {
	Fast   bool // ohne Prüfungen
	KeepIR bool // LLVM-IR neben dem Programm behalten
}

// Build baut aus den Dateien ein Programm neben der ersten Datei und liefert
// dessen Pfad. Die Fehlermeldung nennt Datei und Zeile.
func Build(files []string, opt Options) (out string, err error) {
	crash := func(r any) error {
		return fmt.Errorf("interner Fehler im Compiler, bitte mit dem Programm melden: %v", r)
	}
	defer func() {
		if r := recover(); r != nil {
			out, err = "", crash(r)
		}
	}()
	out, err = build(files, opt)
	var broken runtime.Error
	if errors.As(err, &broken) {
		return "", crash(broken)
	}
	if err != nil {
		return "", errors.New(explain(err, fileNames))
	}
	return out, nil
}
