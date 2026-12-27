// map[string]int als Hashtabelle mit offener Adressierung.
#include <stdlib.h>
#include <string.h>
#include "mem.h"

typedef struct { const char *key; int value; } entry;
typedef struct { entry *e; size_t cap, len; } map;

static size_t hash(const char *s) {
    size_t h = 1469598103934665603u;
    while (*s) h = (h ^ (unsigned char)*s++) * 1099511628211u;
    return h;
}

static entry *find(entry *e, size_t cap, const char *key) {
    size_t i = hash(key) & (cap - 1);
    while (e[i].key && strcmp(e[i].key, key)) i = (i + 1) & (cap - 1);
    return &e[i];
}

map *map_new(void) {
    map *m = ALLOC(sizeof *m);
    if (!m) abort();
    m->cap = 8;
    m->e = ALLOC(m->cap * sizeof *m->e);
    if (!m->e) abort();
    return m;
}

void map_free(map *m) { RAW_FREE(m->e); RAW_FREE(m); }
int map_len(const map *m) { return (int)m->len; }
int map_has(const map *m, const char *key) { return find(m->e, m->cap, key)->key != 0; }

// Fehlt der Schlüssel, ist der Wert 0 (wie in Go).
int map_get(const map *m, const char *key) {
    entry *e = find(m->e, m->cap, key);
    return e->key ? e->value : 0;
}

void map_set(map *m, const char *key, int value) {
    if ((m->len + 1) * 4 > m->cap * 3) {
        size_t cap = m->cap * 2;
        entry *e = ALLOC(cap * sizeof *e);
        if (!e) abort();
        for (size_t i = 0; i < m->cap; i++)
            if (m->e[i].key) *find(e, cap, m->e[i].key) = m->e[i];
        RAW_FREE(m->e);
        m->e = e;
        m->cap = cap;
    }
    entry *e = find(m->e, m->cap, key);
    if (!e->key) { e->key = key; m->len++; }
    e->value = value;
}

// Löscht einen Eintrag und rückt die nachfolgenden auf, damit die Suche heil bleibt.
void map_delete(map *m, const char *key) {
    entry *e = find(m->e, m->cap, key);
    if (!e->key) return;
    size_t mask = m->cap - 1, i = (size_t)(e - m->e), j = i;
    for (;;) {
        j = (j + 1) & mask;
        if (!m->e[j].key) break;
        size_t home = hash(m->e[j].key) & mask;
        if (((j - home) & mask) >= ((j - i) & mask)) {
            m->e[i] = m->e[j];
            i = j;
        }
    }
    m->e[i].key = 0;
    m->len--;
}
