// Laufzeit für "par for": verteilt die Schleife in Häppchen auf alle Kerne.
#include "mem.h"
#include <pthread.h>
#include <stdatomic.h>
#include <unistd.h>

typedef void (*body_fn)(int lo, int hi, void *ctx);
typedef struct { atomic_long next; long hi, chunk; body_fn fn; void *ctx; } job;

static _Thread_local int inside;
#ifdef TACHYS_THREADS
int tachys_threads = TACHYS_THREADS;
#else
int tachys_threads = 0; // 0: so viele wie Kerne
#endif

static void *worker(void *p) {
    job *j = p;
    inside = 1;
    for (;;) {
        long lo = atomic_fetch_add(&j->next, j->chunk);
        if (lo >= j->hi) break;
        long hi = lo + j->chunk < j->hi ? lo + j->chunk : j->hi;
        j->fn((int)lo, (int)hi, j->ctx);
    }
    inside = 0;
    return 0;
}

void tachys_par(int lo, int hi, body_fn fn, void *ctx) {
    long n = (long)hi - lo;
    if (n <= 0) return;
    long cores = tachys_threads > 0 ? tachys_threads : sysconf(_SC_NPROCESSORS_ONLN);
    if (cores > 64) cores = 64;
    // Bei wenigen Durchläufen kosten Threads mehr, als sie bringen.
    if (inside || cores < 2 || n < 1000) { fn(lo, hi, ctx); return; }
    job j = { .hi = hi, .chunk = n / (cores * 8) + 1, .fn = fn, .ctx = ctx };
    atomic_init(&j.next, lo);
    pthread_t t[64];
    int started = 0;
    while (started < cores - 1 && pthread_create(&t[started], 0, worker, &j) == 0) started++;
    worker(&j);
    for (int i = 0; i < started; i++) pthread_join(t[i], 0);
}

// Für reduce: die Teilsummen werden nacheinander addiert.
static pthread_mutex_t reduce_lock = PTHREAD_MUTEX_INITIALIZER;
void tachys_lock(void) { pthread_mutex_lock(&reduce_lock); }
void tachys_unlock(void) { pthread_mutex_unlock(&reduce_lock); }
