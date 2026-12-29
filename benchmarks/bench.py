import shutil, subprocess, time

CFLAGS = ["-O3", "-march=native"]
SAXPY = [
    ("Tachys", "go", [["go", "run", "..", "tachys/bench.ty"]], "tachys/bench"),
    ("C", "clang", [["clang", *CFLAGS, "c/bench.c", "-o", "out/c"]], "out/c"),
    ("C++", "clang++", [["clang++", *CFLAGS, "cpp/bench.cpp", "-o", "out/cpp"]], "out/cpp"),
    ("Go", "go", [["go", "build", "-o", "out/go", "./golang"]], "out/go"),
    ("Rust", "rustc", [["rustc", "-C", "opt-level=3", "-C", "target-cpu=native", "rust/bench.rs", "-o", "out/rust"]], "out/rust"),
    ("Zig", "zig", [["zig", "build-exe", "zig/bench.zig", "-O", "ReleaseFast", "-mcpu=native", "-lc", "-femit-bin=out/zig"]], "out/zig"),
    ("ASM", "clang", [["clang", *CFLAGS, "asm/main.c", "asm/saxpy.S", "-o", "out/asm"]], "out/asm"),
]
HEAVY = [
    ("Tachys par for", "go", [["go", "run", "..", "tachys/heavy.ty"]], "tachys/heavy"),
    ("C ein Kern", "clang", [["clang", *CFLAGS, "c/heavy.c", "../compiler/rt/par.c", "-pthread", "-o", "out/heavy_c"]], "out/heavy_c"),
    ("C Threads", "clang", [["clang", *CFLAGS, "-DTHREADS", "c/heavy.c", "../compiler/rt/par.c", "-pthread", "-o", "out/heavy_t"]], "out/heavy_t"),
]

def race(title, entries):
    print(f"\n== {title} ==")
    ready = []
    for name, tool, steps, exe in entries:
        if not shutil.which(tool):
            print(f"{name:15} übersprungen ({tool} fehlt)")
        elif all(subprocess.run(s).returncode == 0 for s in steps):
            ready.append((name, exe))
        else:
            print(f"{name:15} Build fehlgeschlagen")
    best = {}
    for _ in range(7):
        for name, exe in ready:
            start = time.perf_counter()
            out = subprocess.check_output([exe], text=True).strip()
            t = time.perf_counter() - start
            if name not in best or t < best[name][0]:
                best[name] = (t, out)
    for name, (t, out) in sorted(best.items(), key=lambda item: item[1][0]):
        print(f"{name:15} {t:.3f} s   Ergebnis {out}")

VS = []
for name in ("fib", "map", "objekte", "text", "matrix", "sieb", "woerter", "anhaengen", "teilchen"):
    VS.append((name, [
        ("Tachys", "go", [["go", "run", "..", f"vs/{name}.ty"]], f"vs/{name}"),
        ("C++", "clang++", [["clang++", *CFLAGS, f"vs/{name}.cpp", "-o", f"out/{name}"]], f"out/{name}"),
    ]))

import os
os.makedirs("out", exist_ok=True)
race("saxpy, ein Kern", SAXPY)
race("viel Rechnung pro Element", HEAVY)
# faire Gegenprobe: C++ mit 1 Bit je Zahl
for name, entries in VS:
    if name == "sieb":
        entries.append(("C++ vector<bool>", "clang++", [["clang++", *CFLAGS, "vs/sieb_vector.cpp", "-o", "out/sieb_vector"]], "out/sieb_vector"))

for name, entries in VS:
    race(f"Tachys (sicher) gegen C++: {name}", entries)
