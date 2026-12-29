// map[K]V als Hashtabelle mit offener Adressierung.
// Jeder Platz ist: 8 Byte "belegt", 8 Byte Schlüssel, dann der Wert.
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include "mem.h"

typedef struct { char *e; size_t cap, len, stride, ksize, vsize; int text; } map;

#define SLOT(m, i) ((m)->e + (i) * (m)->stride)
#define USED(s) (*(long long *)(s))
#define KEY(s) ((s) + 8)
#define VALUE(s) ((s) + 16)

static inline size_t hash(const map *m, const void *key) {
    // Zahlen: fast unverändert, so liegen benachbarte Schlüssel auch nebeneinander.
    if (!m->text && m->ksize == 4) {
        unsigned v;
        memcpy(&v, key, 4);
        return v ^ (v >> 16);
    }
    if (!m->text && m->ksize == 8) {
        unsigned long long v;
        memcpy(&v, key, 8);
        return v ^ (v >> 32) ^ (v >> 16);
    }
    const unsigned char *p = m->text ? *(const unsigned char *const *)key : key;
    size_t h = 1469598103934665603u;
    if (m->text)
        for (; *p; p++) h = (h ^ *p) * 1099511628211u;
    else
        for (size_t i = 0; i < m->ksize; i++) h = (h ^ p[i]) * 1099511628211u;
    return h;
}

static inline int same(const map *m, const void *a, const void *b) {
    if (m->text) return !strcmp(*(char *const *)a, *(char *const *)b);
    if (m->ksize == 4) return !memcmp(a, b, 4);
    if (m->ksize == 8) return !memcmp(a, b, 8);
    return !memcmp(a, b, m->ksize);
}

// Platz mit diesem Schlüssel oder der erste freie Platz.
static size_t find(const map *m, const void *key) {
    size_t i = hash(m, key) & (m->cap - 1);
    while (USED(SLOT(m, i)) && !same(m, KEY(SLOT(m, i)), key)) i = (i + 1) & (m->cap - 1);
    return i;
}

map *map_new(long long ksize, long long vsize, int text) {
    map *m = ALLOC(sizeof *m);
    m->ksize = ksize;
    m->vsize = vsize;
    m->text = text;
    m->stride = 16 + (vsize + 7) / 8 * 8;
    m->cap = 8;
    m->len = 0;
    m->e = ALLOC(m->cap * m->stride);
    return m;
}

void map_free(map *m) { RAW_FREE(m->e); RAW_FREE(m); }
int map_len(const map *m) { return (int)m->len; }
int map_has(const map *m, const void *key) { return USED(SLOT(m, find(m, key))) != 0; }

// NULL, wenn der Schlüssel fehlt.
void *map_find(const map *m, const void *key) {
    char *s = SLOT(m, find(m, key));
    return USED(s) ? VALUE(s) : 0;
}

void *map_insert(map *m, const void *key) {
    if ((m->len + 1) * 4 > m->cap * 3) {
        map bigger = *m;
        // len wird als int geliefert, und cap * stride darf nicht überlaufen.
        if (m->cap > 0x40000000 || m->cap > (size_t)-1 / 2 / m->stride) abort();
        bigger.cap = m->cap * 2;
        bigger.e = ALLOC(bigger.cap * m->stride);
        for (size_t i = 0; i < m->cap; i++)
            if (USED(SLOT(m, i)))
                memcpy(SLOT(&bigger, find(&bigger, KEY(SLOT(m, i)))), SLOT(m, i), m->stride);
        RAW_FREE(m->e);
        m->e = bigger.e;
        m->cap = bigger.cap;
    }
    char *s = SLOT(m, find(m, key));
    if (!USED(s)) {
        USED(s) = 1;
        memcpy(KEY(s), key, m->ksize);
        m->len++;
    }
    return VALUE(s);
}

// Löscht einen Eintrag und rückt die nachfolgenden auf, damit die Suche heil bleibt.
void map_delete(map *m, const void *key) {
    size_t mask = m->cap - 1, i = find(m, key), j = i;
    if (!USED(SLOT(m, i))) return;
    for (;;) {
        j = (j + 1) & mask;
        if (!USED(SLOT(m, j))) break;
        size_t home = hash(m, KEY(SLOT(m, j))) & mask;
        if (((j - home) & mask) >= ((j - i) & mask)) {
            memcpy(SLOT(m, i), SLOT(m, j), m->stride);
            i = j;
        }
    }
    memset(SLOT(m, i), 0, m->stride);
    m->len--;
}

// Alle Schlüssel als neues Array, ohne feste Reihenfolge.
void *map_keys(const map *m, int *len) {
    char *out = ALLOC(m->len * m->ksize), *w = out;
    for (size_t i = 0; i < m->cap; i++)
        if (USED(SLOT(m, i))) {
            memcpy(w, KEY(SLOT(m, i)), m->ksize);
            w += m->ksize;
        }
    *len = (int)m->len;
    return out;
}

// Eigene Kopie, z. B. um eine map durch einen Channel zu schicken.
map *map_clone(const map *m) {
    map *c = ALLOC(sizeof *c);
    *c = *m;
    c->e = ALLOC(m->cap * m->stride);
    memcpy(c->e, m->e, m->cap * m->stride);
    return c;
}
