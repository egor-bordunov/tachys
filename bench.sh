#!/bin/sh
# Baut alle Programme und misst je 7 Läufe abwechselnd, der beste zählt.
# Sprachen ohne installierten Compiler werden übersprungen.
cd "$(dirname "$0")" && exec python3 bench.py
