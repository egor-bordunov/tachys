#!/usr/bin/env python3
"""Baut alle Beispiele und vergleicht die Ausgabe. --neu schreibt die Sollwerte neu."""
import glob, os, subprocess, sys

os.chdir(os.path.join(os.path.dirname(os.path.abspath(__file__)), ".."))
failed = 0

def check(name, ok, detail=""):
    global failed
    print(("ok     " if ok else "FEHLER ") + name)
    if not ok:
        failed += 1
        print(detail[:600])

subprocess.run(["go", "build", "-o", "tests/tachys-bin", "."], check=True)
for src in sorted(glob.glob("*.ty")):
    name = src[:-3]
    build = subprocess.run(["tests/tachys-bin", src], capture_output=True, text=True)
    if build.returncode:
        check(name, False, build.stdout + build.stderr)
        continue
    out = subprocess.run(["./" + name], input="17\n", capture_output=True, text=True).stdout
    for f in (name, name + ".ll"):
        os.remove(f)
    want = f"tests/{name}.out"
    if "--neu" in sys.argv:
        open(want, "w").write(out)
    expected = open(want).read() if os.path.exists(want) else None
    check(name, out == expected, out)

# Ein Programm aus mehreren Dateien
r = subprocess.run(["tests/tachys-bin", "beispiele/mehrere/main.ty", "beispiele/mehrere/helfer.ty"], capture_output=True, text=True)
out = subprocess.run(["beispiele/mehrere/main"], capture_output=True, text=True).stdout if r.returncode == 0 else r.stdout + r.stderr
check("beispiele/mehrere", out == "42\n", out)
for f in ("beispiele/mehrere/main", "beispiele/mehrere/main.ll"):
    if os.path.exists(f):
        os.remove(f)

# Ein eigenes Package aus einem Unterordner
r = subprocess.run(["tests/tachys-bin", "beispiele/pakete/main.ty"], capture_output=True, text=True)
out = subprocess.run(["beispiele/pakete/main"], capture_output=True, text=True).stdout if r.returncode == 0 else r.stdout + r.stderr
check("beispiele/pakete", out == "49\n", out)
for f in ("beispiele/pakete/main", "beispiele/pakete/main.ll"):
    if os.path.exists(f):
        os.remove(f)

# Diese Programme müssen scheitern. Die erste Zeile nennt die erwartete Meldung.
for src in sorted(glob.glob("tests/fehler/*.ty")):
    want = open(src).readline().removeprefix("//").strip()
    r = subprocess.run(["tests/tachys-bin", src], capture_output=True, text=True)
    out = r.stdout
    if r.returncode == 0:
        p = subprocess.run(["./" + src[:-3]], capture_output=True, text=True)
        out += p.stderr
        os.remove(src[:-3])
    if os.path.exists(src[:-3] + ".ll"):
        os.remove(src[:-3] + ".ll")
    check(src, want in out, out)

os.remove("tests/tachys-bin")
print(f"{failed} Fehler")
sys.exit(1 if failed else 0)
