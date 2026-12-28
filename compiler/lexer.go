// Lexer: zerlegt Tachys-Quelltext in Tokens.
package compiler

import (
	"fmt"
	"strings"
	"unicode"
)

type Token struct {
	Kind string // IDENT, KEYWORD, INT, FLOAT, STRING, CHAR, OP, END, EOF
	Text string
	Line int
}

var keywords = map[string]bool{
	"package": true, "import": true, "const": true, "par": true,
	"if": true, "else": true, "for": true, "while": true, "break": true, "continue": true, "return": true,
	"true": true, "false": true, "map": true, "file": true, "void": true, "go": true, "chan": true, "select": true, "switch": true, "case": true, "default": true, "struct": true, "enum": true, "typedef": true,
	"int": true, "uint": true, "float": true, "bool": true, "char": true, "string": true,
}

// Längere Operatoren zuerst, damit "+=" nicht als "+" und "=" gelesen wird.
var operators = []string{
	"<<=", ">>=",
	"++", "--", "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "==", "!=", "<=", ">=", "&&", "||", "<<", ">>", "<-",
	"+", "-", "*", "/", "%", "=", "<", ">", "!", "&", "|", "^", "~",
	"(", ")", "{", "}", "[", "]", ",", ".", ":", ";",
}

// Beendet ein Zeilenumbruch nach diesem Token die Anweisung? (wie in Go)
func endsStatement(t Token) bool {
	switch t.Kind {
	case "IDENT", "INT", "FLOAT", "STRING", "CHAR":
		return true
	case "KEYWORD":
		switch t.Text {
		case "return", "break", "continue", "true", "false", "int", "uint", "float", "bool", "char", "string", "file":
			return true
		}
	case "OP":
		switch t.Text {
		case ")", "]", "}", "++", "--":
			return true
		}
	}
	return false
}

func isLetter(r rune) bool { return unicode.IsLetter(r) || r == '_' }
func isDigit(r rune) bool  { return r >= '0' && r <= '9' }

func Lex(src string) ([]Token, error) {
	r := []rune(src)
	var out []Token
	line, i := 1, 0

	at := func(n int) rune {
		if i+n < len(r) {
			return r[i+n]
		}
		return 0
	}
	add := func(kind, text string) { out = append(out, Token{kind, text, line}) }
	end := func() {
		if len(out) > 0 && endsStatement(out[len(out)-1]) {
			add("END", "")
		}
	}

next:
	for i < len(r) {
		c, start := r[i], i
		switch {
		case c == '\n':
			end()
			line++
			i++
		case unicode.IsSpace(c):
			i++
		case c == '/' && at(1) == '/':
			for i < len(r) && r[i] != '\n' {
				i++
			}
		case isLetter(c):
			for i < len(r) && (isLetter(r[i]) || isDigit(r[i])) {
				i++
			}
			word := string(r[start:i])
			if keywords[word] {
				add("KEYWORD", word)
			} else {
				add("IDENT", word)
			}
		case isDigit(c):
			kind := "INT"
			for isDigit(at(0)) {
				i++
			}
			if at(0) == '.' && isDigit(at(1)) {
				kind = "FLOAT"
				i++
				for isDigit(at(0)) {
					i++
				}
			}
			add(kind, string(r[start:i]))
		case c == '"' || c == '\'':
			i++
			for i < len(r) && r[i] != c && r[i] != '\n' {
				if r[i] == '\\' && at(1) != 0 && at(1) != '\n' {
					i++
				}
				i++
			}
			if at(0) != c {
				return nil, fmt.Errorf("Zeile %d: Text nicht geschlossen", line)
			}
			i++
			kind := "STRING"
			if c == '\'' {
				kind = "CHAR"
			}
			add(kind, string(r[start:i]))
		default:
			rest := string(r[i:min(i+3, len(r))])
			for _, op := range operators {
				if strings.HasPrefix(rest, op) {
					add("OP", op)
					i += len(op)
					continue next
				}
			}
			return nil, fmt.Errorf("Zeile %d: unbekanntes Zeichen %q", line, c)
		}
	}
	end()
	add("EOF", "")
	return out, nil
}
