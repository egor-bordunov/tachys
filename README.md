# Tachys

Eine kleine, kompilierte Programmiersprache mit dem Ziel, sehr schnell zu sein
(ταχύς = schnell). Der Compiler ist in Go geschrieben, erzeugt LLVM-IR und baut
das Programm mit `clang`. Frühes Experiment: Sprache und Compiler ändern sich noch.

## Voraussetzungen

Go 1.22 oder neuer und ein aktuelles clang (ab Version 15). macOS oder Linux.

## Schnellstart

```sh
go run . hallo.ty
./hallo
```

Neue Nutzer beginnen mit dem [Guide](GUIDE.md).

## Sprachreferenz

### Programmaufbau

Ein Programm ist eine Datei mit der Endung `.ty`: zuerst `package main`, dann
optional `import "fmt"`, dann Funktionen. `void main()` ist der Start.
Zeilenenden beenden Anweisungen; Semikolons stehen nur im Kopf von `for`.
Kommentare beginnen mit `//`.

### Typen

| Typ | Bedeutung | ohne Wert |
|---|---|---|
| `int` | 32-Bit-Ganzzahl | `0` |
| `float` | 32-Bit-Kommazahl | `0.0` |
| `bool` | `true` / `false` | `false` |
| `string` | Text | `""` |
| `int[]`, `float[]` | Array fester Länge | alles 0 |
| `map[string]int` | Schlüssel zu Zahl | leer |

`const` vor dem Typ verbietet Änderungen. Umwandeln: `float(i)`, `int(f)`.

### Operatoren

`+ - * / %` (`%` nur `int`), `== != < <= > >=`, `&& || !`,
`= += -= *= /= ++ --`. Strings: `+ == != +=`.

### Kontrollfluss

`if` / `else if` / `else`, `while`, `for`, `break`, `continue`, `return`.
Bedingungen stehen in `()`, müssen `bool` sein, und `{}` ist Pflicht.

### Funktionen

```
int quadrat(int x) {
    return x * x
}
```

Arrays und Maps werden als Referenz übergeben, alles andere als Kopie. Ein Array,
das die Funktion ändern darf, darf nicht zweimal im selben Aufruf stehen.
Arrays und Maps können nicht zurückgegeben oder neu zugewiesen werden.

### Eingebaut

| Aufruf | Ergebnis |
|---|---|
| `len(x)` | Länge von Array, Map oder String (bei Strings in Bytes) |
| `has(m, k)` | gibt es den Schlüssel `k`? |

Ein fehlender Schlüssel liefert `0`.

### fmt

| Aufruf | Wirkung |
|---|---|
| `fmt.Print(...)` | ausgeben |
| `fmt.Println(...)` | ausgeben mit Zeilenende |
| `fmt.Sprint(...)` | als `string` zurückgeben |

Der erste Text darf die Platzhalter `{int}`, `{float}`, `{string}`, `{bool}`
enthalten. Ohne Platzhalter werden alle Werte mit Leerzeichen getrennt.

### par for

Verteilt eine Schleife auf alle Kerne (unter 1000 Durchläufen läuft sie normal).

- Form: `par for (int i = a; i < b; i++)`
- Von außen darf nur `array[i]` geändert werden.
- Ein geändertes Array darf nur an der Stelle `[i]` gelesen werden.
- `break` und `return` sind nicht erlaubt.
- Ausgaben aus der Schleife haben keine feste Reihenfolge.

## Was man wissen sollte

- Array-Grenzen werden **nicht** geprüft.
- Überlauf von `int` und Division durch 0 sind undefiniert.
- Neu erzeugte Strings (`+`, `fmt.Sprint`) werden noch nicht freigegeben.

## Noch nicht vorhanden

`struct`, `delete`, andere Map-Typen, eigene Packages, `char`, `int:16`,
Summen über `par for` (`reduce`).

## Benchmarks

```sh
./bench.sh
```

Vergleicht mit C, C++, Go, Rust, Zig und Assembler. Braucht Python 3; fehlende
Compiler werden übersprungen. Ergebnisse hängen stark vom Rechner ab.

## Aufbau

| Datei | Aufgabe |
|---|---|
| `lexer.go` | Quelltext in Tokens |
| `parser.go` | Syntaxbaum |
| `codegen.go`, `par.go`, `fmt.go` | Typprüfung und LLVM-IR |
| `main.go` | ruft clang auf |
| `rt/` | Laufzeit in C (Threads, fmt, Map) |
