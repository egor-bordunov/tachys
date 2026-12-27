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

// Was math.h nicht (oder anders als Go) hat.
#include <math.h>
#include <string.h>

double m_dim(double x, double y) { double d = x - y; return d <= 0 ? 0 : d; }
double m_max(double x, double y) {
    if (isinf(x) && x > 0) return x;
    if (isinf(y) && y > 0) return y;
    if (isnan(x) || isnan(y)) return NAN;
    if (x == 0 && y == 0) return signbit(x) ? y : x;
    return x > y ? x : y;
}
double m_min(double x, double y) {
    if (isinf(x) && x < 0) return x;
    if (isinf(y) && y < 0) return y;
    if (isnan(x) || isnan(y)) return NAN;
    if (x == 0 && y == 0) return signbit(x) ? x : y;
    return x < y ? x : y;
}
double m_erfinv(double x) {
    if (x <= -1 || x >= 1) return x == 1 ? INFINITY : x == -1 ? -INFINITY : NAN;
    // Startwert nach Winitzki, dann Newton
    double l = log1p(-x * x), t = 2 / (3.14159265358979323846 * 0.147) + l / 2;
    double y = copysign(sqrt(sqrt(t * t - l / 0.147) - t), x);
    for (int i = 0; i < 4; i++) y -= (erf(y) - x) / (1.1283791670955126 * exp(-y * y));
    return y;
}
double m_erfcinv(double x) { return m_erfinv(1 - x); }
double m_pow10(int n) { return pow(10, n); }
int m_ilogb(double x) {
    if (isnan(x) || isinf(x)) return 2147483647;
    return x == 0 ? -2147483647 - 1 : ilogb(x);
}
double m_inf(int sign) { return sign >= 0 ? INFINITY : -INFINITY; }
double m_nan(void) { return NAN; }
int m_isnan(double x) { return isnan(x) != 0; }
int m_signbit(double x) { return signbit(x) != 0; }
int m_isfinite(double x) { return isfinite(x) != 0; }
int m_isnormal(double x) { return isnormal(x) != 0; }
int m_isinf(double x, int sign) { return isinf(x) && (sign == 0 || (sign > 0) == (x > 0)); }
unsigned m_float32bits(float x) { unsigned b; memcpy(&b, &x, 4); return b; }
float m_float32frombits(unsigned b) { float x; memcpy(&x, &b, 4); return x; }
unsigned long long m_float64bits(double x) { unsigned long long b; memcpy(&b, &x, 8); return b; }
double m_float64frombits(unsigned long long b) { double x; memcpy(&x, &b, 8); return x; }
double m_frexpfrac(double x) { int e; return isfinite(x) ? frexp(x, &e) : x; }
int m_frexpexp(double x) { int e = 0; if (isfinite(x)) frexp(x, &e); return e; }
double m_modfint(double x) { double i; modf(x, &i); return i; }
double m_modffrac(double x) { double i; return isinf(x) ? NAN : modf(x, &i); }
double m_lgamma(double x) { return lgamma(x); }
int m_lgammasign(double x) { return x < 0 && x != floor(x) && fmod(floor(x), 2) != 0 ? -1 : 1; }
