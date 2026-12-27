// math: Zufallszahlen (xorshift, jeder Thread hat seinen eigenen Zustand).
#include <stdatomic.h>

static atomic_ullong seed = 88172645463325252ull;
static atomic_uint generation = 1, threads;
static _Thread_local unsigned long long state;
static _Thread_local unsigned seen;

void math_seed(int s) {
    atomic_store(&seed, (unsigned long long)s * 2654435761u + 88172645463325252ull);
    atomic_store(&threads, 0);
    atomic_fetch_add(&generation, 1);
}

static unsigned long long next(void) {
    if (seen != atomic_load(&generation)) {
        seen = atomic_load(&generation);
        state = atomic_load(&seed) + atomic_fetch_add(&threads, 1) * 0x9E3779B97F4A7C15ull;
        if (!state) state = 1;
    }
    state ^= state << 13;
    state ^= state >> 7;
    state ^= state << 17;
    return state;
}

double math_random(void) { return (next() >> 11) * (1.0 / 9007199254740992.0); }
int math_randomint(int n) { return n > 0 ? (int)(next() % (unsigned)n) : 0; }
