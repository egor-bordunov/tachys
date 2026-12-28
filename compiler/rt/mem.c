// Speicher für Arrays und new(...).
#include <stdio.h>
#include <signal.h>
#include <unistd.h>
#include "mem.h"

// Endlose Rekursion soll eine Meldung liefern statt nur "Segmentation fault".
static char signal_stack[1 << 16];
static void crashed(int sig) {
    static const char msg[] = "panic: ungültiger Speicherzugriff, meist ein Stack-Überlauf durch endlose Rekursion\n";
    ssize_t n = write(2, msg, sizeof msg - 1);
    (void)n;
    _exit(128 + sig);
}
__attribute__((constructor)) static void catch_crashes(void) {
    stack_t stack = {.ss_sp = signal_stack, .ss_size = sizeof signal_stack};
    struct sigaction action = {0};
    action.sa_handler = crashed;
    action.sa_flags = SA_ONSTACK;
    if (sigaltstack(&stack, 0) == 0) {
        sigaction(SIGSEGV, &action, 0);
        sigaction(SIGBUS, &action, 0);
    }
}

#ifdef TACHYS_GC
static void *out_of_memory(size_t n) {
    fflush(stdout);
    fprintf(stderr, "panic: kein Speicher mehr (%zu Bytes angefordert, siehe gc.max)\n", n);
    exit(2);
}
__attribute__((constructor)) static void start_gc(void) {
#ifdef TACHYS_GC_THREADS
    char markers[24];
    snprintf(markers, sizeof markers, "%llu", TACHYS_GC_THREADS);
    setenv("GC_MARKERS", markers, 0);
#endif
    GC_INIT();
    GC_set_oom_fn(out_of_memory);
#ifdef TACHYS_GC_MAX
    GC_set_max_heap_size((GC_word)TACHYS_GC_MAX);
#endif
#ifdef TACHYS_GC_INITIAL
    GC_expand_hp((size_t)TACHYS_GC_INITIAL);
#endif
#ifdef TACHYS_GC_OFF
    GC_disable();
#endif
}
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

// append: bei Bedarf in einen doppelt so großen Block kopieren. Der alte bleibt
// gültig, solange noch ein Zeiger darauf zeigt.
static void *grow(void **data, int *len, int *room, size_t size, int atomic) {
    if (*len >= *room) {
        if (*room > 0x3fffffff) abort();
        *room = *room < 4 ? 8 : *room * 2;
        size_t bytes = (size_t)*room * size;
        void *bigger = atomic ? STR_ALLOC(bytes) : ALLOC(bytes);
        if (*len) memcpy(bigger, *data, (size_t)*len * size);
        *data = bigger;
    }
    return (char *)*data + (size_t)(*len)++ * size;
}
void *tachys_append(void **data, int *len, int *room, size_t size) { return grow(data, len, room, size, 0); }
void *tachys_append_atomic(void **data, int *len, int *room, size_t size) { return grow(data, len, room, size, 1); }
void tachys_free_slot(void **data) { tachys_free(*data); }
// Neue Plätze sind 0. Der alte Block bleibt für andere Zeiger gültig.
void *tachys_realloc(void *p, size_t n) {
    void *bigger = ALLOC(n);
#ifdef TACHYS_GC
    if (p) {
        size_t old = GC_size(p);
        memcpy(bigger, p, old < n ? old : n);
    }
#endif
    return bigger;
}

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

void tachys_trap(const char *message, const char *file, int line) {
    fflush(stdout);
    fprintf(stderr, "Absturz in %s, Zeile %d: %s\n", file, line, message);
    exit(1);
}

void *tachys_clone(const void *p, size_t n, int atomic) {
    void *copy = atomic ? STR_ALLOC(n) : ALLOC(n);
    if (n) memcpy(copy, p, n);
    return copy;
}
