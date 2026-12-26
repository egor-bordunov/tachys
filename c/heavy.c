// Mit -DTHREADS nutzt C dieselbe Thread-Laufzeit wie Tachys.
#include <stdio.h>
#include <stdlib.h>

void tachys_par(int lo, int hi, void (*fn)(int, int, void *), void *ctx);

typedef struct { const float *x; float *y; } data;

static void work(int lo, int hi, void *p) {
    data *d = p;
    const float *restrict x = d->x;
    float *restrict y = d->y;
    for (int i = lo; i < hi; i++) {
        float v = x[i];
        for (int k = 0; k < 200; k++) v = v * v * 0.5f + 0.1f;
        y[i] = v;
    }
}

int main(void) {
    int n = 100000;
    float *x = calloc(n, sizeof *x), *y = calloc(n, sizeof *y);
    for (int i = 0; i < n; i++) x[i] = (float)(i % 100) * 0.01f;
    data d = { x, y };
    for (int r = 0; r < 20; r++) {
#ifdef THREADS
        tachys_par(0, n, work, &d);
#else
        work(0, n, &d);
#endif
    }
    float sum = 0.0f;
    for (int i = 0; i < n; i++) sum += y[i];
    printf("%g\n", sum);
}
