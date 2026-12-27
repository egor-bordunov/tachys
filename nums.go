// Zahlentypen (int:N, uint:N, float:N) und die Bibliothek math.
package main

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

func init() {
	one := func(name, symbol string) {
		library["math."+name] = libFunc{symbol, "float:64", []string{"float:64"}}
	}
	two := func(name, symbol string) {
		library["math."+name] = libFunc{symbol, "float:64", []string{"float:64", "float:64"}}
	}
	for name, symbol := range map[string]string{
		"Sqrt": "sqrt", "Cbrt": "cbrt", "Sin": "sin", "Cos": "cos", "Tan": "tan",
		"Asin": "asin", "Acos": "acos", "Atan": "atan", "Exp": "exp", "Log": "log",
		"Log2": "log2", "Log10": "log10", "Floor": "floor", "Ceil": "ceil",
		"Round": "round", "Trunc": "trunc", "Abs": "fabs",
	} {
		one(name, symbol)
	}
	for name, symbol := range map[string]string{
		"Pow": "pow", "Atan2": "atan2", "Mod": "fmod", "Min": "fmin", "Max": "fmax", "Hypot": "hypot",
	} {
		two(name, symbol)
	}
	library["math.Random"] = libFunc{"math_random", "float:64", nil}
	library["math.RandomInt"] = libFunc{"math_randomint", "int", []string{"int"}}
	library["math.Seed"] = libFunc{"math_seed", "void", []string{"int"}}
}

var mathConstants = map[string]string{"Pi": "3.141592653589793", "E": "2.718281828459045"}

func allLiterals(e *Expr) bool {
	if e.Kind == "BINARY" {
		return allLiterals(e.Args[0]) && allLiterals(e.Args[1])
	}
	return isLiteral(e)
}
