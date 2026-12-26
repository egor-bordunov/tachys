// Tachys-Compiler. Start: go run . hallo.ty
package main

import (
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed rt/*.c
var runtime embed.FS

func build(file string) error {
	src, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	toks, err := Lex(string(src))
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
	for _, name := range []string{"par.c", "fmt.c", "map.c", "io.c"} {
		code, err := runtime.ReadFile("rt/" + name)
		if err != nil {
			return err
		}
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, code, 0644); err != nil {
			return err
		}
		args = append(args, path)
	}
	cmd := exec.Command("clang", args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Benutzung: go run . datei.ty")
		os.Exit(1)
	}
	if err := build(os.Args[1]); err != nil {
		fmt.Println("Fehler:", err)
		os.Exit(1)
	}
}
