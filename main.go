// Tachys-Compiler. Start: go run . beispiele/hallo.ty
package main

import (
	"fmt"
	"os"

	"tachys/compiler"
)

func main() {
	files, fast := os.Args[1:], false
	if len(files) > 0 && files[0] == "-fast" {
		files, fast = files[1:], true
	}
	if len(files) == 0 {
		fmt.Println("Benutzung: go run . [-fast] datei.ty [weitere.ty ...]")
		os.Exit(1)
	}
	if err := compiler.Build(files, fast); err != nil {
		fmt.Println("Fehler:", err)
		os.Exit(1)
	}
}
