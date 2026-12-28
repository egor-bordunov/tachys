// Speicherverwaltung. Mit bdw-gc (TACHYS_GC) werden unbenutzte Strings
// automatisch freigegeben, ohne die Bibliothek bleiben sie im Speicher.
#ifndef TACHYS_MEM_H
#define TACHYS_MEM_H
#include <stdlib.h>
#include <string.h>

#ifdef TACHYS_GC
#define GC_THREADS
#include <gc.h>
#define RAW_ALLOC(n) GC_malloc(n)
#define RAW_ATOMIC(n) GC_malloc_atomic(n)
#define RAW_REALLOC(p, n) GC_realloc(p, n)
// Nichts wird von Hand freigegeben: so kann kein Zeiger ins Leere zeigen.
#define RAW_FREE(p) ((void)(p))
#else
#define RAW_ALLOC(n) calloc(1, n)
#define RAW_ATOMIC(n) malloc(n)
#define RAW_REALLOC(p, n) realloc(p, n)
#define RAW_FREE(p) ((void)(p))
#endif

static inline void *checked(void *p) {
    if (!p) abort();
    return p;
}
// Für Speicher, der Zeiger enthalten kann (wird durchsucht und ist genullt).
static inline void *ALLOC(size_t n) { return checked(RAW_ALLOC(n ? n : 1)); }
// Für reine Daten wie Text: der Collector muss sie nicht durchsuchen.
static inline void *STR_ALLOC(size_t n) { return checked(RAW_ATOMIC(n ? n : 1)); }
#endif
