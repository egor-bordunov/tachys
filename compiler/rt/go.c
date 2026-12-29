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
        } else {
            stuck = 0; // jemand kann noch etwas tun: von vorn zählen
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

// Wie in Go: Jeder Channel hat eine Schlange wartender Sender und Empfänger.
// Passt ein Partner, wird der Wert direkt übergeben. Alles unter einem lock.
typedef struct waiter waiter;
typedef struct { int done, chosen, ok; pthread_cond_t cond; } sleeper; // lebt auf dem Stack
struct waiter { sleeper *owner; void *value; int index; waiter *prev, *next; };
typedef struct { waiter *first, *last; } queue;
typedef struct {
    char *data;
    size_t size, cap, len, head;
    int closed;
    queue receivers, senders;
} channel;
typedef struct { channel *c; void *value; int send; } select_case;

static void push(queue *q, waiter *w) {
    w->next = 0;
    w->prev = q->last;
    if (q->last) q->last->next = w;
    else q->first = w;
    q->last = w;
}
static void drop(queue *q, waiter *w) {
    if (w->prev) w->prev->next = w->next;
    else if (q->first == w) q->first = w->next;
    else return; // schon entfernt
    if (w->next) w->next->prev = w->prev;
    else q->last = w->prev;
    w->prev = w->next = 0;
}
// Erster Wartender, der noch nicht von jemand anderem bedient wurde.
static waiter *partner(queue *q) {
    for (waiter *w = q->first; w; w = w->next)
        if (!w->owner->done) {
            drop(q, w);
            return w;
        }
    return 0;
}
static void wake(waiter *w, int ok) {
    w->owner->done = 1;
    w->owner->chosen = w->index;
    w->owner->ok = ok;
    progress++;
    pthread_cond_signal(&w->owner->cond);
}

static int try_send(channel *c, const void *value) {
    if (c->closed) die("senden auf einen geschlossenen Channel");
    waiter *w = partner(&c->receivers);
    if (w) {
        memcpy(w->value, value, c->size);
        wake(w, 1);
        return 1;
    }
    if (c->len == c->cap) return 0;
    memcpy(c->data + (c->head + c->len) % c->cap * c->size, value, c->size);
    c->len++;
    progress++;
    return 1;
}
// ok = 0 heißt: geschlossen und leer. value behält dann seinen Startwert.
static int try_recv(channel *c, void *value, int *ok) {
    *ok = 1;
    if (c->len) {
        memcpy(value, c->data + c->head * c->size, c->size);
        memset(c->data + c->head * c->size, 0, c->size);
        c->head = (c->head + 1) % c->cap;
        c->len--;
        waiter *w = partner(&c->senders); // Platz frei: nächster Sender rückt nach
        if (w) {
            memcpy(c->data + (c->head + c->len) % c->cap * c->size, w->value, c->size);
            c->len++;
            wake(w, 1);
        }
        progress++;
        return 1;
    }
    waiter *w = partner(&c->senders); // ohne Puffer: direkt vom Sender
    if (w) {
        memcpy(value, w->value, c->size);
        wake(w, 1);
        return 1;
    }
    *ok = 0;
    return c->closed;
}

// Führt genau einen der Fälle aus und liefert seine Nummer, -1 für default.
int chan_select(select_case *cases, int n, int has_default, int *ok) {
    static unsigned turn;
    pthread_mutex_lock(&lock);
    unsigned start = turn++;
    *ok = 1;
    for (int k = 0; k < n; k++) { // nicht immer beim ersten Fall beginnen
        int i = (int)((start + (unsigned)k) % (unsigned)n);
        select_case *s = &cases[i];
        if (s->send ? try_send(s->c, s->value) : try_recv(s->c, s->value, ok)) {
            pthread_mutex_unlock(&lock);
            return i;
        }
    }
    if (has_default) {
        pthread_mutex_unlock(&lock);
        return -1;
    }
    // Die statische Initialisierung erlaubt POSIX nicht für Variablen auf dem Stack.
    sleeper self = {.ok = 1};
    pthread_cond_init(&self.cond, 0);
    waiter nodes[n > 0 ? n : 1];
    for (int i = 0; i < n; i++) {
        nodes[i] = (waiter){&self, cases[i].value, i, 0, 0};
        push(cases[i].send ? &cases[i].c->senders : &cases[i].c->receivers, &nodes[i]);
    }
    while (!self.done) block(&self.cond);
    for (int i = 0; i < n; i++) drop(cases[i].send ? &cases[i].c->senders : &cases[i].c->receivers, &nodes[i]);
    pthread_cond_destroy(&self.cond);
    if (cases[self.chosen].send && !self.ok) die("senden auf einen geschlossenen Channel");
    *ok = self.ok;
    pthread_mutex_unlock(&lock);
    return self.chosen;
}

channel *chan_new(long long size, int cap) {
    if (cap < 0) die("die Größe eines Channels darf nicht negativ sein");
    channel *c = ALLOC(sizeof *c);
    c->size = size;
    c->cap = cap;
    c->data = ALLOC((size_t)cap * size);
    return c;
}
void chan_send(channel *c, void *value) {
    select_case s = {c, value, 1};
    int ok;
    chan_select(&s, 1, 0, &ok);
}
int chan_recv(channel *c, void *value) {
    select_case s = {c, value, 0};
    int ok;
    chan_select(&s, 1, 0, &ok);
    return ok;
}
void chan_close(channel *c) {
    pthread_mutex_lock(&lock);
    if (c->closed) die("Channel ist schon geschlossen");
    c->closed = 1;
    progress++;
    for (waiter *w; (w = partner(&c->receivers));) wake(w, 0);
    for (waiter *w; (w = partner(&c->senders));) wake(w, 0);
    pthread_mutex_unlock(&lock);
}
int chan_len(channel *c) {
    pthread_mutex_lock(&lock);
    int n = (int)c->len;
    pthread_mutex_unlock(&lock);
    return n;
}
int chan_cap(channel *c) { return (int)c->cap; }
