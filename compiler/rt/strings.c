// Die Bibliothek strings. Positionen zählen Bytes (wie in Go).
// Jede Funktion, die Text liefert, liefert eine neue Kopie.
#include <ctype.h>
#include <stdlib.h>
#include <string.h>

#include "mem.h"
#include "case.h"

static char *copy(const char *s, size_t n) {
    char *r = STR_ALLOC(n + 1);
    memcpy(r, s, n);
    r[n] = 0;
    return r;
}

// Länge des UTF-8-Zeichens, das bei s beginnt.
static size_t width(const char *s) {
    size_t n = 1;
    while (s[0] && ((unsigned char)s[n] & 0xC0) == 0x80) n++;
    return n;
}

static int in(char c, const char *set) { return c && strchr(set, c) != 0; }

int st_index(const char *s, const char *sub) {
    const char *p = strstr(s, sub);
    return p ? (int)(p - s) : -1;
}
int st_lastindex(const char *s, const char *sub) {
    size_t n = strlen(s), m = strlen(sub);
    if (m > n) return -1;
    for (size_t i = n - m + 1; i-- > 0;)
        if (!memcmp(s + i, sub, m)) return (int)i;
    return -1;
}
int st_indexbyte(const char *s, int c) {
    const char *p = (char)c ? strchr(s, (char)c) : 0;
    return p ? (int)(p - s) : -1;
}
int st_lastindexbyte(const char *s, int c) {
    const char *p = (char)c ? strrchr(s, (char)c) : 0;
    return p ? (int)(p - s) : -1;
}
int st_indexany(const char *s, const char *set) {
    size_t i = strcspn(s, set);
    return s[i] ? (int)i : -1;
}
int st_lastindexany(const char *s, const char *set) {
    for (size_t i = strlen(s); i-- > 0;)
        if (in(s[i], set)) return (int)i;
    return -1;
}
int st_contains(const char *s, const char *sub) { return strstr(s, sub) != 0; }
int st_containsany(const char *s, const char *set) { return st_indexany(s, set) >= 0; }
int st_containsbyte(const char *s, int c) { return st_indexbyte(s, c) >= 0; }
int st_hasprefix(const char *s, const char *p) { return !strncmp(s, p, strlen(p)); }
int st_hassuffix(const char *s, const char *p) {
    size_t n = strlen(s), m = strlen(p);
    return m <= n && !strcmp(s + n - m, p);
}
int st_count(const char *s, const char *sub) {
    int k = 0;
    size_t m = strlen(sub);
    if (!m) {
        for (; *s; s += width(s)) k++;
        return k + 1;
    }
    for (const char *p = s; (p = strstr(p, sub)); p += m) k++;
    return k;
}
static int sign(int v) { return (v > 0) - (v < 0); }
int st_compare(const char *a, const char *b) { return sign(strcmp(a, b)); }
int st_comparen(const char *a, const char *b, int n) { return n > 0 ? sign(strncmp(a, b, n)) : 0; }
int st_equalfold(const char *a, const char *b) {
    while (*a && tolower((unsigned char)*a) == tolower((unsigned char)*b)) a++, b++;
    return !*a && !*b;
}
// strspn und strcspn aus string.h
int st_span(const char *s, const char *set) { return (int)strspn(s, set); }
int st_cspan(const char *s, const char *set) { return (int)strcspn(s, set); }

static int utf8_get(const char *s, int *code) {
    const unsigned char *u = (const unsigned char *)s;
    int n = u[0] < 0x80 ? 1 : (u[0] & 0xE0) == 0xC0 ? 2 : (u[0] & 0xF0) == 0xE0 ? 3 : (u[0] & 0xF8) == 0xF0 ? 4 : 0;
    int c = n == 1 ? u[0] : n ? u[0] & (0x7F >> n) : 0;
    for (int i = 1; i < n; i++) {
        if ((u[i] & 0xC0) != 0x80) n = 0;
        else c = c << 6 | (u[i] & 0x3F);
    }
    if (!n) { *code = -1; return 1; }
    *code = c;
    return n;
}
static int utf8_put(char *w, int c) {
    if (c < 0x80) { w[0] = c; return 1; }
    int n = c < 0x800 ? 2 : c < 0x10000 ? 3 : 4;
    for (int i = n - 1; i > 0; i--, c >>= 6) w[i] = 0x80 | (c & 0x3F);
    w[0] = (0xF00 >> n) | c;
    return n;
}
static int convert(int c, const int (*table)[2], int size) {
    int lo = 0, hi = size;
    while (lo < hi) {
        int mid = (lo + hi) / 2;
        if (table[mid][0] == c) return table[mid][1];
        if (table[mid][0] < c) lo = mid + 1;
        else hi = mid;
    }
    return c;
}
static char *mapcase(const char *s, const int (*table)[2], int size) {
    char *r = STR_ALLOC(strlen(s) * 2 + 1), *w = r;
    int upper = table == upper_table;
    while (*s) {
        unsigned char a = (unsigned char)*s;
        if (a < 0x80) { // ASCII ohne Tabelle
            if (upper ? a >= 'a' && a <= 'z' : a >= 'A' && a <= 'Z') a ^= 32;
            *w++ = (char)a;
            s++;
            continue;
        }
        int c, n = utf8_get(s, &c);
        if (c < 0) *w++ = *s;
        else w += utf8_put(w, convert(c, table, size));
        s += n;
    }
    *w = 0;
    return r;
}
char *st_toupper(const char *s) { return mapcase(s, upper_table, sizeof upper_table / sizeof *upper_table); }
char *st_tolower(const char *s) { return mapcase(s, lower_table, sizeof lower_table / sizeof *lower_table); }

// Teilstring von from bis vor to. Zu große oder kleine Werte werden gekappt.
char *st_sub(const char *s, int from, int to) {
    int n = (int)strlen(s);
    if (from < 0) from = 0;
    if (to > n) to = n;
    if (from >= to) return copy("", 0);
    return copy(s + from, to - from);
}
char *st_before(const char *s, const char *sep) {
    const char *p = strstr(s, sep);
    return copy(s, p ? (size_t)(p - s) : strlen(s));
}
char *st_after(const char *s, const char *sep) {
    const char *p = strstr(s, sep);
    if (!p) return copy("", 0);
    p += strlen(sep);
    return copy(p, strlen(p));
}

char *st_repeat(const char *s, int count) {
    size_t n = strlen(s);
    if (count < 0 || (n && (size_t)count > 0x7fffffff / n)) abort();
    char *r = STR_ALLOC(n * count + 1);
    for (int i = 0; i < count; i++) memcpy(r + i * n, s, n);
    r[n * count] = 0;
    return r;
}

char *st_replace(const char *s, const char *old, const char *new, int limit) {
    size_t m = strlen(old), k = strlen(new), n = strlen(s);
    int found = st_count(s, old);
    if (limit >= 0 && limit < found) found = limit;
    char *r = STR_ALLOC(n + (size_t)found * k + 1), *w = r;
    for (int i = 0; i < found; i++) {
        size_t skip = m ? (size_t)(strstr(s, old) - s) : (i ? width(s) : 0);
        memcpy(w, s, skip);
        w += skip;
        memcpy(w, new, k);
        w += k;
        s += skip + m;
    }
    strcpy(w, s);
    return r;
}
char *st_replaceall(const char *s, const char *old, const char *new) {
    return st_replace(s, old, new, -1);
}

static char *trim(const char *s, const char *set, int left, int right) {
    size_t a = 0, b = strlen(s);
    while (left && a < b && in(s[a], set)) a++;
    while (right && b > a && in(s[b - 1], set)) b--;
    return copy(s + a, b - a);
}
#define SPACE " \t\n\v\f\r"
char *st_trim(const char *s, const char *set) { return trim(s, set, 1, 1); }
char *st_trimleft(const char *s, const char *set) { return trim(s, set, 1, 0); }
char *st_trimright(const char *s, const char *set) { return trim(s, set, 0, 1); }
char *st_trimspace(const char *s) { return trim(s, SPACE, 1, 1); }
char *st_trimprefix(const char *s, const char *p) {
    if (st_hasprefix(s, p)) s += strlen(p);
    return copy(s, strlen(s));
}
char *st_trimsuffix(const char *s, const char *p) {
    size_t n = strlen(s);
    if (st_hassuffix(s, p)) n -= strlen(p);
    return copy(s, n);
}

// Teilt wie in Go. keep: Trenner am Stück lassen, limit: höchstens so viele Teile.
static char **split(const char *s, const char *sep, int keep, int limit, int *len) {
    size_t m = strlen(sep);
    int parts;
    if (!m) parts = st_count(s, "") - 1;
    else parts = st_count(s, sep) + 1;
    if (limit >= 0 && limit < parts) parts = limit;
    char **r = ALLOC(sizeof *r * parts);
    for (int i = 0; i < parts; i++) {
        size_t end, next;
        if (i == parts - 1) end = next = strlen(s);
        else if (!m) end = next = width(s);
        else {
            end = strstr(s, sep) - s;
            next = end + m;
        }
        r[i] = copy(s, keep ? next : end);
        s += next;
    }
    *len = parts;
    return r;
}
char **st_split(const char *s, const char *sep, int *len) { return split(s, sep, 0, -1, len); }
char **st_splitn(const char *s, const char *sep, int n, int *len) { return split(s, sep, 0, n, len); }
char **st_splitafter(const char *s, const char *sep, int *len) { return split(s, sep, 1, -1, len); }
char **st_splitaftern(const char *s, const char *sep, int n, int *len) { return split(s, sep, 1, n, len); }

// Wörter zwischen beliebig viel Leerraum.
char **st_fields(const char *s, int *len) {
    char **r = ALLOC(sizeof *r * (strlen(s) / 2 + 1));
    int k = 0;
    for (;;) {
        s += strspn(s, SPACE);
        if (!*s) break;
        size_t n = strcspn(s, SPACE);
        r[k++] = copy(s, n);
        s += n;
    }
    *len = k;
    return r;
}

char *st_join(char **parts, int n, const char *sep) {
    size_t m = strlen(sep), total = 0;
    for (int i = 0; i < n; i++) total += strlen(parts[i]) + (i ? m : 0);
    char *r = STR_ALLOC(total + 1), *w = r;
    for (int i = 0; i < n; i++) {
        if (i) w = (char *)memcpy(w, sep, m) + m;
        size_t k = strlen(parts[i]);
        w = (char *)memcpy(w, parts[i], k) + k;
    }
    *w = 0;
    return r;
}

// Builder: Text stückweise zusammenbauen, ohne jedes Mal alles zu kopieren.
typedef struct { char *s; size_t len, cap; } builder;

static void grow(builder *b, const char *s, size_t n) {
    if (b->len + n + 1 > b->cap) {
        size_t cap = (b->len + n + 1) * 2;
        char *t = STR_ALLOC(cap);
        memcpy(t, b->s, b->len);
        b->s = t;
        b->cap = cap;
    }
    memcpy(b->s + b->len, s, n);
    b->len += n;
}
builder *st_newbuilder(void) {
    builder *b = ALLOC(sizeof *b);
    b->s = STR_ALLOC(16);
    b->cap = 16;
    b->len = 0;
    return b;
}
void st_write(builder *b, const char *s) { grow(b, s, strlen(s)); }
void st_writebyte(builder *b, int c) { char x = (char)c; if (x) grow(b, &x, 1); }
char *st_text(builder *b) { return copy(b->s, b->len); }
int st_builderlen(builder *b) { return (int)b->len; }
void st_reset(builder *b) { b->len = 0; }

// Reader: einen String Stück für Stück lesen.
typedef struct { const char *s; int pos, len; } reader;

reader *st_newreader(const char *s) {
    reader *r = ALLOC(sizeof *r);
    r->s = s;
    r->pos = 0;
    r->len = (int)strlen(s);
    return r;
}
int st_readbyte(reader *r) { return r->pos < r->len ? (unsigned char)r->s[r->pos++] : -1; }
void st_unreadbyte(reader *r) { if (r->pos > 0) r->pos--; }
int st_readrune(reader *r) {
    if (r->pos >= r->len) return -1;
    int c;
    r->pos += utf8_get(r->s + r->pos, &c);
    return c < 0 ? 0xFFFD : c;
}
void st_seek(reader *r, int pos) { r->pos = pos < 0 ? 0 : pos > r->len ? r->len : pos; }
int st_readerlen(reader *r) { return r->len - r->pos; }

// Wie Gos Replacer: Paare alt, neu, alt, neu ...
char *st_replacepairs(const char *s, char **pairs, int n) {
    builder *b = st_newbuilder();
    int empty = 0;
    for (;;) {
        int hit = -1;
        for (int i = 0; i + 1 < n && hit < 0; i += 2) {
            size_t m = strlen(pairs[i]);
            if (m ? !strncmp(s, pairs[i], m) : !empty) hit = i;
        }
        if (hit >= 0) {
            st_write(b, pairs[hit + 1]);
            s += strlen(pairs[hit]);
            empty = !*pairs[hit];
            if (!empty) continue;
        }
        if (!*s) break;
        size_t w = width(s);
        grow(b, s, w);
        s += w;
        empty = 0;
    }
    return st_text(b);
}

// Varianten mit eigener Funktion. Sie arbeiten auf Bytes (char).
typedef unsigned char (*pred)(char);
typedef char (*mapper)(char);

int st_indexfunc(const char *s, pred f) {
    for (int i = 0; s[i]; i++)
        if (f(s[i]) & 1) return i;
    return -1;
}
int st_lastindexfunc(const char *s, pred f) {
    for (int i = (int)strlen(s); i-- > 0;)
        if (f(s[i]) & 1) return i;
    return -1;
}
int st_containsfunc(const char *s, pred f) { return st_indexfunc(s, f) >= 0; }

static char *trimfunc(const char *s, pred f, int left, int right) {
    size_t a = 0, b = strlen(s);
    while (left && a < b && (f(s[a]) & 1)) a++;
    while (right && b > a && (f(s[b - 1]) & 1)) b--;
    return copy(s + a, b - a);
}
char *st_trimfunc(const char *s, pred f) { return trimfunc(s, f, 1, 1); }
char *st_trimleftfunc(const char *s, pred f) { return trimfunc(s, f, 1, 0); }
char *st_trimrightfunc(const char *s, pred f) { return trimfunc(s, f, 0, 1); }

// Ergibt die Funktion 0, fällt das Zeichen weg.
char *st_map(mapper f, const char *s) {
    char *r = STR_ALLOC(strlen(s) + 1), *w = r;
    for (; *s; s++) {
        char c = f(*s);
        if (c) *w++ = c;
    }
    *w = 0;
    return r;
}
char **st_fieldsfunc(const char *s, pred f, int *len) {
    char **r = ALLOC(sizeof *r * (strlen(s) / 2 + 1));
    int k = 0;
    while (*s) {
        while (*s && (f(*s) & 1)) s++;
        const char *start = s;
        while (*s && !(f(*s) & 1)) s++;
        if (s > start) r[k++] = copy(start, s - start);
    }
    *len = k;
    return r;
}
