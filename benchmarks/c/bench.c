#include <stdio.h>
#include <stdlib.h>

static void saxpy(float a, int n, const float *restrict x, float *restrict y) {
    for (int i = 0; i < n; i++) y[i] = a * x[i] + y[i];
}

int main(void) {
    int n = 100000;
    float *x = calloc(n, sizeof *x), *y = calloc(n, sizeof *y);
    for (int i = 0; i < n; i++) x[i] = (float)(i % 100) * 0.01f;
    for (int r = 0; r < 20000; r++) saxpy(0.001f, n, x, y);
    float sum = 0.0f;
    for (int i = 0; i < n; i++) sum += y[i];
    printf("%g\n", sum);
    free(x);
    free(y);
}
