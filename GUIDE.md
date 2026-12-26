# Tachys-Guide

Lege eine Datei `start.ty` an und baue sie nach jedem Schritt mit
`go run . start.ty && ./start`.

## 1. Hallo

```
package main

import "fmt"

void main() {
    fmt.Println("Hallo Welt")
}
```

## 2. Variablen und Schleifen

```
package main

import "fmt"

void main() {
    int summe = 0
    for (int i = 1; i <= 10; i++) {
        summe += i
    }
    fmt.Println("Summe: {int}", summe)   // Summe: 55
}
```

## 3. Funktionen und Arrays

```
package main

import "fmt"

int groesstes(const int[] a) {
    int best = a[0]
    for (int i = 1; i < len(a); i++) {
        if (a[i] > best) {
            best = a[i]
        }
    }
    return best
}

void main() {
    int[] zahlen = {4, 17, 8}
    fmt.Println("Größte Zahl: {int}", groesstes(zahlen))   // Größte Zahl: 17
}
```

## 4. Maps und Strings

```
package main

import "fmt"

void main() {
    map[string]int alter = {"anna": 30}
    alter["ben"] = 25
    alter["ben"]++

    string name = "be" + "n"
    if (has(alter, name)) {
        fmt.Println("{string} ist {int}", name, alter[name])   // ben ist 26
    }
}
```

## 5. Alle Kerne nutzen

```
package main

import "fmt"

void main() {
    int n = 1000000
    float[n] werte
    par for (int i = 0; i < n; i++) {
        werte[i] = float(i) * 0.5
    }
    fmt.Println("Letzter Wert: {float}", werte[n - 1])   // Letzter Wert: 500000 (auf 6 Stellen gerundet)
}
```

Mehr steht in der [README](README.md).
