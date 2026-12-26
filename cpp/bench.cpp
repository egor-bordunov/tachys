#include <cstdio>
#include <vector>

static void saxpy(float a, const float *__restrict x, float *__restrict y, int n) {
    for (int i = 0; i < n; i++) y[i] = a * x[i] + y[i];
}

int main() {
    const int n = 100000;
    std::vector<float> x(n), y(n);
    for (int i = 0; i < n; i++) x[i] = float(i % 100) * 0.01f;
    for (int r = 0; r < 20000; r++) saxpy(0.001f, x.data(), y.data(), n);
    float sum = 0;
    for (float v : y) sum += v;
    std::printf("%g\n", sum);
}
