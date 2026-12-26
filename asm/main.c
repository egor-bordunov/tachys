#include <stdio.h>
#include <stdlib.h>

void saxpy(float a, const float *x, float *y, long n);

int main(void) {
    int n = 100000;
    float *x = calloc(n, sizeof *x), *y = calloc(n, sizeof *y);
    for (int i = 0; i < n; i++) x[i] = (float)(i % 100) * 0.01f;
    for (int r = 0; r < 20000; r++) saxpy(0.001f, x, y, n);
    float sum = 0.0f;
    for (int i = 0; i < n; i++) sum += y[i];
    printf("%g\n", sum);
}
