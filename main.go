// Tachys-Compiler.
//
//	go build                 erzeugt den Befehl ./tachys
//	tachys datei.ty          baut das Programm "datei"
//	tachys run datei.ty      baut und startet es
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"tachys/compiler"
)

const usage = `Benutzung:
  tachys [build] [Optionen] datei.ty [weitere.ty ...]
  tachys run [Optionen] datei.ty [weitere.ty ...] [-- Argumente]
  tachys version

Optionen:
  -fast   ohne Grenz- und null-Prüfungen
  -ll     das erzeugte LLVM-IR behalten

Einstellungen für ein Projekt stehen in tachys.mod.`

const version = "Tachys 0.2"

func main() {
	args := os.Args[1:]
	run := false
	if len(args) > 0 {
		switch args[0] {
		case "run":
			run, args = true, args[1:]
		case "build":
			args = args[1:]
		case "version":
			fmt.Println(version)
			return
		case "help", "-h", "--help":
			fmt.Println(usage)
			return
		}
	}
	var opt compiler.Options
	var files, rest []string
	for i, a := range args {
		if a == "--" {
			rest = args[i+1:]
			break
		}
		switch {
		case a == "-fast":
			opt.Fast = true
		case a == "-ll":
			opt.KeepIR = true
		case strings.HasPrefix(a, "-"):
			fmt.Printf("Unbekannte Option %s\n\n%s\n", a, usage)
			os.Exit(2)
		default:
			files = append(files, a)
		}
	}
	if len(files) == 0 {
		fmt.Println(usage)
		os.Exit(2)
	}
	out, err := compiler.Build(files, opt)
	if err != nil {
		fmt.Println("Fehler:", err)
		os.Exit(1)
	}
	if !run {
		return
	}
	path, err := filepath.Abs(out)
	if err != nil {
		fmt.Println("Fehler:", err)
		os.Exit(1)
	}
	cmd := exec.Command(path, rest...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() >= 0 {
			os.Exit(exit.ExitCode())
		}
		fmt.Println("Fehler:", err)
		os.Exit(1)
	}
}
