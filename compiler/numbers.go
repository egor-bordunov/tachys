// Zahlentypen (int:N, uint:N, float:N) und die Bibliothek math.
package compiler

import "strings"

var intBits = map[string]int{
	"int": 32, "int:8": 8, "int:16": 16, "int:64": 64,
	"uint": 32, "uint:8": 8, "uint:16": 16, "uint:64": 64,
}

func isInt(t string) bool   { return intBits[t] > 0 }
func isUint(t string) bool  { return strings.HasPrefix(t, "uint") }
func isFloat(t string) bool { return t == "float" || t == "float:64" }

// extend verbreitert eine Ganzzahl: mit Vorzeichen (sext) oder ohne (zext).
func (g *gen) extend(t, v, to string) string {
	op := "sext"
	if isUint(t) || t == "char" {
		op = "zext"
	}
	return g.op("%s %s %s to %s", op, llType[t], v, to)
}

// unsigned ersetzt die Anweisungen, die bei uint anders sind.
func unsigned(code string) string {
	switch code {
	case "sdiv":
		return "udiv"
	case "srem":
		return "urem"
	case "ashr":
		return "lshr"
	}
	return strings.Replace(strings.TrimSuffix(code, " nsw"), "icmp s", "icmp u", 1)
}

func allLiterals(e *Expr) bool {
	if e.Kind == "BINARY" {
		return allLiterals(e.Args[0]) && allLiterals(e.Args[1])
	}
	return isLiteral(e)
}
