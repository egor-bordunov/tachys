// Dateien und Eingabe (nach dem Vorbild von stdio.h). Eine fehlgeschlagene
// Datei ist NULL; alle Funktionen kommen damit zurecht.
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include "mem.h"

static char *copy(const char *s, size_t n) {
    char *r = STR_ALLOC(n + 1);
    if (!r) abort();
    if (n) memcpy(r, s, n);
    r[n] = 0;
    return r;
}

// Liest eine Zeile beliebiger Länge, ohne das Zeilenende.
static char *read_line(FILE *f) {
    char *s = 0;
    size_t n = 0, cap = 0;
    int c;
    while (f && (c = fgetc(f)) != EOF && c != '\n') {
        if (n + 1 > cap) {
            cap = cap * 2 + 64;
            s = RAW_REALLOC(s, cap);
            if (!s) abort();
        }
        s[n++] = (char)c;
    }
    if (n && s[n - 1] == '\r') n--;
    char *r = copy(s, n);
    RAW_FREE(s);
    return r;
}

// Ein "file" zeigt auf diese Box. Nach io.Close ist sie leer,
// deshalb ist jeder weitere Zugriff harmlos.
typedef struct { FILE *f; } box;

static FILE *get(void *h) { return h ? ((box *)h)->f : 0; }

void *io_open(const char *path, const char *mode) {
    box *b = malloc(sizeof *b);
    if (!b) abort();
    b->f = fopen(path, mode);
    return b;
}
void io_close(void *h) {
    if (get(h)) { fclose(get(h)); ((box *)h)->f = 0; }
}
// Am Ende des Blocks: schließen und die Box freigeben.
void io_drop(void *h) { io_close(h); free(h); }

int io_ok(void *h) { return get(h) != 0; }
int io_eof(void *h) {
    FILE *f = get(h);
    if (!f) return 1;
    int c = fgetc(f);
    if (c == EOF) return 1;
    ungetc(c, f);
    return 0;
}
int io_error(void *h) { return !get(h) || ferror(get(h)); }
char *io_readline(void *h) { return read_line(get(h)); }
int io_readbyte(void *h) { return get(h) ? fgetc(get(h)) : -1; }
void io_writebyte(void *h, int c) { if (get(h)) fputc(c, get(h)); }
void io_seek(void *h, int pos) { if (get(h)) fseek(get(h), pos, SEEK_SET); }
void io_rewind(void *h) { if (get(h)) rewind(get(h)); }
int io_tell(void *h) { return get(h) ? (int)ftell(get(h)) : -1; }
FILE *io_handle(void *h) { return get(h); }
int io_remove(const char *path) { return remove(path) == 0; }
int io_rename(const char *a, const char *b) { return rename(a, b) == 0; }

char *in_readline(void) { return read_line(stdin); }
int in_readint(void) { char *s = read_line(stdin); int v = (int)strtol(s, 0, 10); RAW_FREE(s); return v; }
float in_readfloat(void) { char *s = read_line(stdin); float v = strtof(s, 0); RAW_FREE(s); return v; }
int in_readbyte(void) { return getchar(); }
int in_eof(void) { return io_eof(stdin); }
void out_putbyte(int c) { putchar(c); }
int str_toint(const char *s) { return (int)strtol(s, 0, 10); }
float str_tofloat(const char *s) { return strtof(s, 0); }
