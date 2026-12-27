// Speicher für Arrays und new(...).
#include "mem.h"

#ifdef TACHYS_GC
__attribute__((constructor)) static void start_gc(void) { GC_INIT(); }
#endif

void *tachys_calloc(size_t n, size_t size) {
    if (size && n > (size_t)-1 / size) abort();
    return ALLOC(n * size);
}
void *tachys_calloc_atomic(size_t n, size_t size) {
    if (size && n > (size_t)-1 / size) abort();
    void *p = STR_ALLOC(n * size);
    memset(p, 0, n * size);
    return p;
}
void tachys_free(void *p) {
    if (p) RAW_FREE(p);
}

#include <stdio.h>

// append: bei Bedarf verdoppeln, dann die Adresse des neuen Platzes liefern.
void *tachys_append(void **data, int *len, int *room, size_t size) {
    if (*len >= *room) {
        if (*room > 0x3fffffff) abort();
        *room = *room < 4 ? 8 : *room * 2;
        *data = checked(RAW_REALLOC(*data, (size_t)*room * size));
    }
    return (char *)*data + (size_t)(*len)++ * size;
}
void tachys_free_slot(void **data) { tachys_free(*data); }
void *tachys_realloc(void *p, size_t n) { return checked(RAW_REALLOC(p, n ? n : 1)); }

void tachys_bounds(long long index, long long size, int line, const char *file) {
    fflush(stdout);
    fprintf(stderr, "Absturz in %s, Zeile %d: Index %lld, aber die Länge ist %lld\n", file, line, index, size);
    exit(1);
}

void tachys_panic(const char *msg) {
    fflush(stdout);
    fprintf(stderr, "panic: %s\n", msg);
    exit(2);
}
