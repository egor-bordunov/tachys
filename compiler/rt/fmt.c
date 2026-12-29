// Die Bibliothek fmt. Jeder Thread sammelt seinen Text in einem eigenen Puffer,
// damit sich Ausgaben aus "par for" nicht innerhalb einer Zeile mischen.
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include "mem.h"

static _Thread_local char *buf;
static _Thread_local size_t len, cap;

static void append(const char *s, size_t n) {
    if (len + n + 1 > cap) {
        cap = (len + n + 1) * 2;
        buf = realloc(buf, cap);
        if (!buf) abort();
    }
    memcpy(buf + len, s, n);
    len += n;
    buf[len] = 0;
}

void fmt_str(const char *s) { append(s, strlen(s)); }
void fmt_int(int v) {
    char t[16], *p = t + sizeof t;
    unsigned u = v < 0 ? 0u - (unsigned)v : (unsigned)v;
    do *--p = (char)('0' + u % 10); while (u /= 10);
    if (v < 0) *--p = '-';
    append(p, (size_t)(t + sizeof t - p));
}
void fmt_float(double v) { char t[32]; append(t, snprintf(t, sizeof t, "%g", v)); }
void fmt_bool(int v) { fmt_str(v ? "true" : "false"); }

void fmt_print(void) {
    if (len) fwrite(buf, 1, len, stdout);
    len = 0;
}

// Gibt den gesammelten Text als neuen String zurück.
char *fmt_take(void) {
    char *s = STR_ALLOC(len + 1);
    if (!s) abort();
    if (len) memcpy(s, buf, len);
    s[len] = 0;
    len = 0;
    return s;
}

// "a" + "b"
char *str_concat(const char *a, const char *b) {
    size_t x = strlen(a), y = strlen(b);
    char *s = STR_ALLOC(x + y + 1);
    if (!s) abort();
    memcpy(s, a, x);
    memcpy(s + x, b, y + 1);
    return s;
}

// Mit Formatangabe, z. B. {float:.2}. Der Compiler baut und prüft das Format.
// Kurze Ergebnisse (fast alle) bleiben auf dem Stack, nur lange brauchen malloc.
#define FORMATTED(name, type)                                   \
    void name(const char *f, type v) {                          \
        char small[128];                                        \
        int n = snprintf(small, sizeof small, f, v);            \
        if (n < 0) return;                                      \
        if ((size_t)n < sizeof small) {                         \
            append(small, (size_t)n);                           \
            return;                                             \
        }                                                       \
        char *t = malloc((size_t)n + 1);                        \
        if (!t) abort();                                        \
        snprintf(t, (size_t)n + 1, f, v);                       \
        append(t, (size_t)n);                                   \
        free(t);                                                \
    }
FORMATTED(fmtf_int, int)
FORMATTED(fmtf_float, double)
FORMATTED(fmtf_str, const char *)

FILE *io_handle(void *h);

void fmt_write(void *h) {
    FILE *f = io_handle(h);
    if (f && len) fwrite(buf, 1, len, f);
    len = 0;
}

void fmt_long(long long v) { char t[32]; append(t, snprintf(t, sizeof t, "%lld", v)); }
FORMATTED(fmtf_long, long long)
void fmt_char(int c) { char x = (char)c; append(&x, 1); }

// Neuer String aus n Zeichen, für string(c) und string(char[]).
char *str_from(const char *p, int n) {
    char *s = STR_ALLOC((size_t)n + 1);
    if (!s) abort();
    if (n) memcpy(s, p, n);
    s[n] = 0;
    return s;
}

void fmt_ulong(unsigned long long v) { char t[32]; append(t, snprintf(t, sizeof t, "%llu", v)); }
// float:64 mit 15 Stellen, ohne Nullen am Ende
void fmt_double(double v) { char t[40]; append(t, snprintf(t, sizeof t, "%.15g", v)); }
