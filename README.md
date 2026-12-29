# Tachys

Eine kleine, kompilierte Programmiersprache mit dem Ziel, sehr schnell zu sein
(ταχύς = schnell). Der Compiler ist in Go geschrieben, erzeugt LLVM-IR und baut
das Programm mit `clang`. Frühes Experiment: Sprache und Compiler ändern sich noch.

## Voraussetzungen

Go 1.22 oder neuer und ein aktuelles clang (ab Version 15). macOS oder Linux.

## Schnellstart

```sh
go run . beispiele/hallo.ty
./beispiele/hallo
```

Neue Nutzer beginnen mit dem [Guide](docs/GUIDE.md).

## Compiler benutzen

```sh
go build                          # erzeugt ./tachys
./tachys programm.ty              # baut das Programm "programm"
./tachys run programm.ty          # baut und startet es
./tachys run main.ty helfer.ty    # mehrere Dateien
./tachys -fast programm.ty        # ohne Prüfungen
python3 tests/run.py              # alle Tests
python3 tests/fuzz.py             # Compiler mit kaputtem Code prüfen
./benchmarks/bench.sh             # Benchmarks
```

`go install` legt `tachys` in `$(go env GOPATH)/bin`. Liegt der Ordner im `PATH`,
geht überall `tachys datei.ty`. `clang` und `bdw-gc` müssen installiert bleiben.

## tachys.mod

Einstellungen für ein Projekt. Die Datei liegt neben der ersten `.ty`-Datei oder darüber.

```
module meinprojekt
gc = on               // off: nie aufräumen (schneller, aber Speicher wächst)
gc.initial = 64MB     // Heap am Start, weniger Aufräumläufe
gc.max = 2GB          // Obergrenze, danach Abbruch
gc.threads = 4        // Threads des Collectors
threads = 8           // Threads für par for
checks = on           // off wie -fast
```

Größen: `B`, `KB`, `MB`, `GB`. Geänderte Werte gelten erst nach neuem Bauen.

## runtime (im Programm)

`import "runtime"`: `GCOff()`, `GCOn()`, `GCCollect()`, `SetMemoryLimit(bytes)`,
`MemoryUsed()`, `HeapSize()`, `TotalAlloc()`, `Collections()`, `NumCPU()`, `SetThreads(n)`.
Auch mit ausgeschaltetem Collector bleibt das Programm speichersicher.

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
- Felder können `int`, `float`, `bool`, `string`, enum oder struct sein und Arrays fester Größe, noch keine Maps.
- Arrays davon gehen: `Spieler[10] team`, dann `team[0].name = "Ben"`.
- enum-Werte schreibt man ohne Präfix. Ausgegeben wird ihr Name, `int(PROFI)` liefert die Nummer.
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

### Zeiger

```
int x = 1
int* p = &x
*p = 5

Node* n = new(Node)   // auf dem Heap, alles auf 0
n.wert = 3            // Felder ohne ->, der Punkt reicht
free(n)
```

`free` darf man schreiben, es gibt aber nichts sofort frei: das macht der Garbage
Collector. So zeigt kein Zeiger auf freigegebenen Speicher. Ein `null`-Zeiger beendet
das Programm mit Datei und Zeile (außer mit `-fast`). Mit `gc = off` wird gar nichts
freigegeben, der Speicher wächst.
In Arrays aus einfachen Werten (`int[]`, `float[]` ...) darf kein Zeiger zeigen,
damit der Compiler sie weiter schnell machen kann. In `par for` gibt es keine Zeiger.

### Methoden

```
void (Spieler* s) triff(int p) {   // Zeiger: ändert das Objekt
    s.punkte += p
}

int (Spieler s) doppelt() {        // ohne Stern: arbeitet auf einer Kopie
    return s.punkte * 2
}

anna.triff(10)
```

### Arrays in structs und als Rückgabewert

Im struct hat ein Array eine feste Größe (`int[3] treffer`) und wird mit dem
struct kopiert. Es kann nicht als `int[]` an Funktionen übergeben werden.

```
int[] quadrate(int n) {
    int[n] a
    return a
}

int[] q = quadrate(6)   // räumt später der Collector auf
```

Das Ergebnis muss direkt in einer neuen Variable landen. Wird ein Parameter
zurückgegeben, entsteht eine Kopie.

### Enum-Nummern

`enum Code { OK = 200, NICHT_DA = 404, DANACH }` (`DANACH` ist 405). Ein enum ohne
Startwert beginnt mit dem ersten Eintrag.

### strings

`import "strings"`, nach dem Vorbild von Go und `string.h`.

| Zweck | Funktionen |
|---|---|
| Suchen | `Contains`, `ContainsAny`, `ContainsByte`, `Index`, `IndexByte`, `IndexAny`, `LastIndex`, `LastIndexByte`, `LastIndexAny`, `Count`, `Span`, `CSpan` |
| Vergleichen | `Compare`, `CompareN`, `EqualFold`, `HasPrefix`, `HasSuffix` |
| Ausschneiden | `Sub(s, von, bis)`, `Before(s, sep)`, `After(s, sep)`, `Trim`, `TrimLeft`, `TrimRight`, `TrimSpace`, `TrimPrefix`, `TrimSuffix` |
| Ändern | `ToUpper`, `ToLower`, `Repeat`, `Replace(s, alt, neu, n)`, `ReplaceAll` |
| Teilen und verbinden | `Split`, `SplitN`, `SplitAfter`, `SplitAfterN`, `Fields`, `Join` |

```
string[] teile = strings.Split("a,b,c", ",")
fmt.Println(strings.Join(teile, " | "))   // a | b | c
```

Positionen zählen Bytes, wie in Go. `ToUpper` und `ToLower` können auch Umlaute.
Ein `string[]` aus `Split` oder `Fields` muss direkt in einer neuen Variable landen.

**Builder und Reader** sind eigene Typen:

```
builder b = strings.NewBuilder()
strings.Write(b, "Hallo")
strings.WriteByte(b, '!')
fmt.Println(strings.Text(b), strings.BuilderLen(b))   // Hallo! 6

reader r = strings.NewReader("abc")
fmt.Println(strings.ReadByte(r))   // 97, am Ende -1
```

Dazu gibt es `Reset`, `UnreadByte`, `ReadRune`, `Seek` und `ReaderLen`.
`ReplacePairs(s, paare)` ersetzt wie Gos `Replacer`: `paare` ist `{alt, neu, alt, neu}`.

**Mit eigener Funktion:** `IndexFunc`, `LastIndexFunc`, `ContainsFunc`, `TrimFunc`,
`TrimLeftFunc`, `TrimRightFunc` und `FieldsFunc` erwarten `bool f(char c)`,
`Map(f, s)` erwartet `char f(char c)` (0 entfernt das Zeichen). Sie arbeiten auf Bytes.

### copy und fill

`copy(ziel, quelle)` kopiert zwischen Arrays und liefert die Anzahl (wie `memmove`),
`fill(array, wert)` setzt alle Elemente (wie `memset`).

### Speicher

Unbenutzte Strings räumt der Boehm-Collector weg. Installation:
`brew install bdw-gc` (macOS) oder `apt install libgc-dev` (Linux).
Er ist Pflicht und gibt Strings, Arrays, Maps und Objekte frei.

### Wachsende Arrays

```
int[] a = {}
append(a, 1)          // oder wie in Go: a = append(a, 1)
```

`append` geht nur bei Arrays, die in derselben Funktion angelegt wurden, nicht bei Parametern.

### Grenzprüfung

Ein falscher Index beendet das Programm mit Datei, Zeile, Index und Länge. Geprüft
werden Arrays, auch die in structs. Zeiger (`p[i]`) und Strings (`s[i]`) nicht.

### malloc, realloc, sizeof

```
int* p = malloc(int, 4)   // 4 Werte, auf 0
p[2] = 7
p = realloc(p, 100)       // neue Plätze haben keinen festen Wert
free(p)
int n = sizeof(int)       // 4
```

### Maps mit beliebigen Typen

```
map[int]string namen = {1: "eins"}
map[string]Punkt orte = {}
```

Schlüssel: `string`, Ganzzahlen, `char`, `bool` oder enum. Werte: einfache Typen, structs, Zeiger.
Fehlt ein Schlüssel, kommt 0, `""` bzw. ein leeres struct. `keys(m)` liefert alle Schlüssel
als Array (Reihenfolge nicht festgelegt).

### Mehrere Rückgabewerte und Fehler

```
(int, string) teile(int a, int b) {
    if (b == 0) {
        return 0, "Division durch 0"
    }
    return a / b, ""
}

int q, string err = teile(7, 0)
if (err != "") {
    panic(err)            // Meldung ausgeben und abbrechen
}
q, _ = teile(8, 2)
```

### defer und range

`defer f(x)` läuft am Ende des **Blocks**, in dem es steht (nicht erst am Ende der
Funktion wie in Go), in umgekehrter Reihenfolge. Die Werte werden erst dann gelesen.

```
for (i, v := range zahlen) { }    // Index und Wert
for (v := range zahlen) { }       // nur der Wert
```

`range` geht mit einer Array- oder String-Variable.

### Eigene Packages

`import "mathe"` lädt alle `.ty`-Dateien aus dem Ordner `mathe/` neben der ersten
Datei. Sie beginnen mit `package mathe`. Aufruf: `mathe.Quadrat(7)`. Nur
Funktionen mit großem Anfangsbuchstaben sind von außen sichtbar. Typen und globale
Variablen teilen sich noch alle Packages. Beispiel: `beispiele/pakete`.

### Funktionen als Werte

```
func(int) int f = doppelt
int anwenden(func(int) int g, int x) { return g(x) }
```

Nur ohne Arrays und maps in der Signatur, und nicht in `par for`.

### Generics

```
T groesser[T](T a, T b) {
    if (a > b) {
        return a
    }
    return b
}

groesser[int](3, 9)        // der Typ wird immer angegeben
```

### Mehrdimensionale Arrays

`int[3][4] g`, Zugriff `g[i][j]`, als Parameter `int[][4] g`. Die erste Größe darf
variabel sein, die weiteren sind feste Zahlen (nur Zahlen, `char`, `bool`).

### float:64, uint und math

| Typ | Größen | ohne Angabe |
|---|---|---|
| `int` | `int:8`, `int:16`, `int:32`, `int:64` | 32 Bit |
| `uint` (ohne Vorzeichen) | `uint:8`, `uint:16`, `uint:32`, `uint:64` | 32 Bit |
| `float` | `float:32`, `float:64` | 32 Bit |

Gemischtes Rechnen braucht eine Umwandlung, z. B. `float:64(a) * b`. `float:64` wird
mit bis zu 15 Stellen ausgegeben.

`import "math"`: `Sqrt`, `Cbrt`, `Pow`, `Exp`, `Log`, `Log2`, `Log10`, `Sin`, `Cos`,
`Tan`, `Asin`, `Acos`, `Atan`, `Atan2`, `Hypot`, `Floor`, `Ceil`, `Round`, `Trunc`,
`Abs`, `Mod`, `Min`, `Max` (alle mit `float:64`), dazu `math.Pi`, `math.E`,
`math.Random()` (0 bis unter 1), `math.RandomInt(n)` und `math.Seed(s)`.
Ohne `Seed` kommt bei jedem Start dieselbe Zufallsfolge.

### Header

Jede Bibliothek hat eine Header-Datei in `compiler/lib/`, dort stehen alle Funktionen und
Konstanten. Eine Zeile verbindet den Tachys-Namen mit der C-Funktion:

```
float:64 Sqrt(float:64 x) = "sqrt"
```

Eingebunden wird ein Header mit `import`.

| Header | Inhalt |
|---|---|
| `compiler/lib/os.th` | Argumente (`os.Args`), Umgebung, Dateien und Ordner, Prozess |
| `compiler/lib/math.th` | Go `math` und C `math.h`, Konstanten, Zufall |
| `compiler/lib/stdlib.th` | `Atoi`, `Strtol`, Sortieren und Suchen, `System`, `Exit` |
| `compiler/lib/strings.th`, `compiler/lib/io.th`, `compiler/lib/fmt.th` | wie oben beschrieben |

`os`-Funktionen mit `bool` melden Erfolg, die Ursache steht in `os.Error()`.
Wo Go zwei Ergebnisse liefert, gibt es zwei Funktionen (`FrexpFrac`, `FrexpExp`,
`ModfInt`, `ModfFrac`, `Lgamma`, `LgammaSign`). `Sincos` sind `Sin` und `Cos`.

### go und Channels

```
void rechne(int n, chan int raus) {
    raus <- n * n
}

chan int c = make(chan int, 10)   // 10 Plätze
for (int i = 0; i < 100; i++) {
    go rechne(i, c)
}
int summe = 0
for (int i = 0; i < 100; i++) {
    summe += <-c
}
sync.Wait()                       // import "sync": auf alle Aufgaben warten
```

Die Aufgaben liegen in einer Warteschlange. Es laufen so viele Threads wie Kerne
(`threads` in `tachys.mod`), ein freier holt sich sofort die nächste. Wartet ein Thread
an einem Channel, springt ein weiterer ein. Warten alle aufeinander, bricht das Programm
mit „Deadlock“ ab.

Damit keine Datenrennen entstehen, bekommen Aufgaben nur Kopien (Zahlen, `string`,
enum, structs ohne Zeiger) und Channels, und sie dürfen keine globalen Variablen ändern.
Lesen dürfen sie nur `const` und globale Variablen, die nirgends im Programm geändert
werden, auch nicht über Funktionen, die sie aufrufen.

**Channels wie in Go:**

```
chan int c = make(chan int)        // ohne Puffer: Sender und Empfänger treffen sich
chan int p = make(chan int, 8)     // 8 Plätze, len(p) und cap(p)
close(p)
for (v := range p) { }             // bis geschlossen und leer
int v, bool ok = <-p               // ok = false: geschlossen
select {
case v := <-c:
    fmt.Println(v)
case p <- 1:
default:
    fmt.Println("nichts bereit")
}
```

`v, ok := <-c` geht auch im `case`. Arrays und maps werden als **Kopie** verschickt
(`chan int[]`, `chan map[string]int`). Zeiger gehen nicht durch Channels.

Noch anders als in Go: keine reinen Sende- oder Empfangs-Typen (`<-chan`), und eine
wartende Aufgabe belegt einen ganzen Thread.

### bool-Arrays als Bitfeld

Ein `bool[n]`, das nur mit `a[i]`, `len(a)` und `range` benutzt wird, speichert der
Compiler automatisch mit 1 Bit je Wert. Wird es weitergereicht, kopiert oder in
`par for` benutzt, bleibt es bei 1 Byte je Wert.

### par for

Verteilt eine Schleife auf alle Kerne (unter 1000 Durchläufen läuft sie normal).

- Form: `par for (int i = a; i < b; i++)`
- Von außen darf nur `array[i]` geändert werden.
- Funktionen, die Channels, `go` oder `sync.Wait` benutzen, sind nicht erlaubt.
- Ein geändertes Array darf nur an der Stelle `[i]` gelesen werden.
- `break` und `return` sind nicht erlaubt.
- Ausgaben aus der Schleife haben keine feste Reihenfolge.

## Noch nicht vorhanden

Methoden auf generischen Typen und generische structs, Closures, Interfaces,
Maps und Arrays in structs mit variabler Größe, eigene Typen je Package.

## Benchmarks

```sh
./benchmarks/bench.sh
```

Vergleicht mit C, C++, Go, Rust, Zig und Assembler. Braucht Python 3; fehlende
Compiler werden übersprungen. Ergebnisse hängen stark vom Rechner ab.

## Aufbau

```
main.go        der Befehl: liest die Argumente
compiler/      der Compiler
  lib/         Header der Bibliotheken
  rt/          Laufzeit in C
beispiele/     Programme in Tachys
tests/         run.py, erwartete Ausgaben, Fehlerfälle
benchmarks/    Vergleich mit anderen Sprachen
docs/          Guide
```

Dateien in `compiler/`:

| Datei | Aufgabe |
|---|---|
| `build.go` | Ablauf, Aufruf von clang, Fehlermeldungen |
| `lexer.go`, `parser.go`, `types.go`, `packages.go`, `headers.go` | Quelltext, Header und Packages einlesen |
| `codegen.go`, `statements.go` | Typprüfung und LLVM-IR |
| `numbers.go`, `pointers.go`, `memory.go`, `copy.go`, `maps.go` | Zahlen, Zeiger, Speicher, Maps |
| `features.go`, `par.go` | Generics, range, defer, `par for` |
| `library.go`, `print.go` | Aufrufe der Bibliotheken und Ausgabe |
