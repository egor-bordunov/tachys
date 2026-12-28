// go-Aufgaben und Channels. Alle Aufgaben liegen in einer Warteschlange. Es laufen
// so viele Threads wie Kerne; wer fertig ist, holt sich sofort die nächste.
// Wartet ein Thread an einem Channel, springt bei Bedarf ein neuer ein.
#include <errno.h>
#include <stdio.h>
#include <sys/time.h>
#include <unistd.h>
#include "mem.h"
#include <pthread.h>

typedef struct task { void (*fn)(void *); void *ctx; struct task *next; } task;

extern int tachys_threads;
static pthread_mutex_t lock = PTHREAD_MUTEX_INITIALIZER;
static pthread_cond_t work = PTHREAD_COND_INITIALIZER, done = PTHREAD_COND_INITIALIZER;
static task *first, *last;
static int threads, idle, blocked;
static long pending;
static unsigned long progress; // zählt jede Bewegung, für die Deadlock-Erkennung
static _Thread_local int in_task;

static void die(const char *message) {
    fflush(stdout);
    fprintf(stderr, "panic: %s\n", message);
    _exit(2);
}

static int cores(void) {
    return tachys_threads > 0 ? tachys_threads : (int)sysconf(_SC_NPROCESSORS_ONLN);
}

static void *worker(void *unused);

// Startet einen Thread, wenn Arbeit wartet und ein Kern frei ist. Nur mit lock.
static void help(void) {
    if (!first) return;
    if (idle > 0) {
        pthread_cond_signal(&work);
        return;
    }
    if (threads - blocked >= cores() || threads >= 10000) return;
    pthread_t t;
    if (pthread_create(&t, 0, worker, 0) == 0) {
        pthread_detach(t);
        threads++;
    } else if (threads == 0) {
        die("kein Thread lässt sich starten");
    }
}

static void *worker(void *unused) {
    (void)unused;
    in_task = 1;
    pthread_mutex_lock(&lock);
    for (;;) {
        while (!first) {
            idle++;
            pthread_cond_wait(&work, &lock);
            idle--;
        }
        task *t = first;
        first = t->next;
        if (!first) last = 0;
        progress++;
        pthread_mutex_unlock(&lock);
        t->fn(t->ctx);
        pthread_mutex_lock(&lock);
        progress++;
        if (--pending == 0) pthread_cond_broadcast(&done);
    }
    return 0;
}

void tachys_go(void (*fn)(void *), void *ctx) {
    task *t = ALLOC(sizeof *t);
    t->fn = fn;
    t->ctx = ctx;
    t->next = 0;
    pthread_mutex_lock(&lock);
    if (last) last->next = t;
    else first = t;
    last = t;
    pending++;
    help();
    pthread_mutex_unlock(&lock);
}

// Wartet auf eine Bedingung. Wenn eine Sekunde lang niemand mehr etwas tun
// kann, ist es ein Deadlock.
static void block(pthread_cond_t *cond) {
    static unsigned long seen;
    static int stuck;
    blocked++;
    help();
    struct timeval now;
    gettimeofday(&now, 0);
    struct timespec until = {now.tv_sec, now.tv_usec * 1000L + 100000000L};
    if (until.tv_nsec >= 1000000000L) until.tv_sec++, until.tv_nsec -= 1000000000L;
    if (pthread_cond_timedwait(cond, &lock, &until) == ETIMEDOUT) {
        // blocked enthält auch das Hauptprogramm, threads nicht.
        if (!first && blocked + idle == threads + 1) {
            if (seen != progress) seen = progress, stuck = 0;
            else if (++stuck > 10 * (threads + 1)) die("Deadlock, alle warten aufeinander");
        }
    }
    blocked--;
}

void tg_wait(void) {
    if (in_task) die("sync.Wait geht nicht in einer go-Funktion");
    pthread_mutex_lock(&lock);
    while (pending > 0) block(&done);
    pthread_mutex_unlock(&lock);
}

typedef struct {
    char *data;
    size_t size, cap, len, head;
    pthread_cond_t filled, freed;
} channel;

channel *chan_new(long long size, int cap) {
    if (cap < 1) die("ein Channel braucht mindestens 1 Platz");
    channel *c = ALLOC(sizeof *c);
    c->size = size;
    c->cap = cap;
    c->len = c->head = 0;
    c->data = ALLOC((size_t)cap * size);
    pthread_cond_init(&c->filled, 0);
    pthread_cond_init(&c->freed, 0);
    return c;
}

void chan_send(channel *c, const void *value) {
    pthread_mutex_lock(&lock);
    while (c->len == c->cap) block(&c->freed);
    memcpy(c->data + (c->head + c->len) % c->cap * c->size, value, c->size);
    c->len++;
    progress++;
    pthread_cond_signal(&c->filled);
    pthread_mutex_unlock(&lock);
}

void chan_recv(channel *c, void *value) {
    pthread_mutex_lock(&lock);
    while (c->len == 0) block(&c->filled);
    memcpy(value, c->data + c->head * c->size, c->size);
    memset(c->data + c->head * c->size, 0, c->size);
    c->head = (c->head + 1) % c->cap;
    c->len--;
    progress++;
    pthread_cond_signal(&c->freed);
    pthread_mutex_unlock(&lock);
}

int chan_len(channel *c) {
    pthread_mutex_lock(&lock);
    int n = (int)c->len;
    pthread_mutex_unlock(&lock);
    return n;
}
