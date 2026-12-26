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
optional `import "fmt"` und `import "io"`, dann Funktionen. `void main()` ist der Start.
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

### fmt: Ausgabe und Eingabe

| Aufruf | Wirkung |
|---|---|
| `fmt.Print`, `fmt.Println` | ausgeben |
| `fmt.Sprint`, `fmt.Sprintln` | als `string` zurückgeben |
| `fmt.ReadLine()`, `ReadInt()`, `ReadFloat()` | eine Zeile lesen |
| `fmt.ReadByte()`, `PutByte(c)` | einzelnes Byte (`-1` am Ende) |
| `fmt.EOF()` | ist die Eingabe zu Ende? |
| `fmt.ToInt(s)`, `ToFloat(s)` | Text in Zahl (ungültig ergibt 0) |

Der erste Text darf Platzhalter enthalten: `{int}`, `{float}`, `{string}`, `{bool}`.
Angaben nach `:` steuern die Form: `{float:.2}`, `{int:05}`, `{int:x}`, `{string:-8}`.
Ohne Platzhalter werden die Werte mit Leerzeichen getrennt.

### io: Dateien

`import "io"`. Eine Datei wird am Ende ihres Blocks automatisch geschlossen, früher mit `io.Close(f)`.

| Aufruf | Wirkung |
|---|---|
| `file f = io.Open(pfad, "r")` | öffnen (`"r"`, `"w"`, `"a"`, wie in C) |
| `io.Ok(f)`, `io.Error(f)`, `io.EOF(f)` | Zustand prüfen |
| `io.ReadLine(f)`, `io.ReadByte(f)` | lesen |
| `io.Write(f, ...)`, `io.Writeln(f, ...)`, `io.WriteByte(f, c)` | schreiben |
| `io.Seek(f, pos)`, `io.Tell(f)`, `io.Rewind(f)` | Position |
| `io.Remove(pfad)`, `io.Rename(alt, neu)` | verwalten, liefert `bool` |

### struct, enum, typedef

```
typedef int Punkte

enum Rang { NEULING, PROFI, MEISTER }

struct Spieler {
    string name
    Punkte punkte
    Rang rang
}

Spieler s = {"Anna", 10, PROFI}   // {} ergibt ein leeres struct
s.punkte += 5
fmt.Println(s.name, s.punkte, s.rang)   // Anna 15 PROFI
```

- Ein struct wird wie in C **kopiert**: beim Zuweisen, Übergeben und Zurückgeben.
- Felder können `int`, `float`, `bool`, `string`, enum oder struct sein, noch keine Arrays oder Maps.
- Arrays davon gehen: `Spieler[10] team`, dann `team[0].name = "Ben"`.
- enum-Werte schreibt man ohne Präfix. Ausgegeben wird ihr Name, `int(PROFI)` liefert die Nummer (ab 0). Eigene Nummern (`A = 5`) gehen noch nicht.
- `typedef` gibt `int`, `float`, `bool`, `string`, struct oder enum einen neuen Namen. `typedef struct { ... } Name` geht auch.

### switch

```
switch (ampel) {
case ROT:
    fmt.Println("stopp")
case GELB, GRUEN:
    fmt.Println("weiter")
default:
    fmt.Println("?")
}
```

Kein Durchfallen wie in C. `break` verlässt den `switch`. Geht mit Ganzzahlen, `char`, `string` und enum.

### Zahlen, char und Strings

- Größen: `int:8`, `int:16`, `int:32` (= `int`), `int:64`. Gemischtes Rechnen braucht eine Umwandlung, z. B. `int:64(k)`. Zahlen wie `5` passen sich an.
- `char` ist ein Byte: `'a'`. `s[i]` liest ein Byte aus einem String.
- Umwandeln: `int(c)`, `char(65)`, `string(c)`, `string(buf)` für `char[]`.
- Bit-Operatoren: `& | ^ ~ << >>`, auch als `&=`, `<<=` usw. Wie in Go bindet `&` stärker als `==`.

### Globale Variablen

`const int MAX = 100` oder `int zaehler` außerhalb von Funktionen. Nur einfache Werte mit festem Startwert. Funktionen, die sie ändern, dürfen nicht in `par for` aufgerufen werden.

### delete und reduce

`delete(m, "schluessel")` entfernt einen Eintrag aus einer Map.

```
int summe = 0
par for (int i = 0; i < 100000; i++) reduce(+: summe) {
    summe += i % 10
}
```

`reduce` geht mit `+` für `int` und `float`. Bei `float` können die letzten Stellen je nach Lauf abweichen.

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
- Neu erzeugte Strings (`+`, `Sprint`, `ReadLine`) werden noch nicht freigegeben.

## Noch nicht vorhanden

Eigene Packages und mehrere Dateien, Zeiger, Methoden, andere Map-Typen als
`map[string]int`, Arrays oder Maps in structs, Arrays als Rückgabewert,
eigene Enum-Nummern und das Freigeben neu erzeugter Strings.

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
| `codegen.go`, `par.go`, `fmt.go`, `lib.go` | Typprüfung und LLVM-IR |
| `main.go` | ruft clang auf |
| `rt/` | Laufzeit in C (Threads, fmt, io, Map) |
