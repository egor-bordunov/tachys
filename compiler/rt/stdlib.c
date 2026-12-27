// stdlib: nach C stdlib.h.
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

void sl_abort(void) { abort(); }
void sl_quickexit(int status) { _exit(status); }
int sl_atoi(const char *s) { return atoi(s); }
long long sl_atol(const char *s) { return atoll(s); }
double sl_atof(const char *s) { return atof(s); }
long long sl_strtol(const char *s, int base) { return strtoll(s, 0, base); }
unsigned long long sl_strtoul(const char *s, int base) { return strtoull(s, 0, base); }
int sl_rand(void) { return rand(); }
void sl_srand(int seed) { srand((unsigned)seed); }
int sl_abs(int n) { return n < 0 ? (int)(0u - (unsigned)n) : n; }
long long sl_labs(long long n) { return n < 0 ? (long long)(0ull - (unsigned long long)n) : n; }
static int bad(int a, int b) { return b == 0 || (b == -1 && a == -2147483647 - 1); }
int sl_div(int a, int b) { return bad(a, b) ? 0 : a / b; }
int sl_mod(int a, int b) { return bad(a, b) ? 0 : a % b; }
int sl_system(const char *c) { return system(c); }

#define COMPARE(name, type)                                  \
    static int name(const void *a, const void *b) {          \
        type x = *(const type *)a, y = *(const type *)b;     \
        return (x > y) - (x < y);                            \
    }
COMPARE(ints, int)
COMPARE(floats, float)
COMPARE(doubles, double)
static int texts(const void *a, const void *b) { return strcmp(*(char *const *)a, *(char *const *)b); }

void sl_sortints(int *a, int n) { qsort(a, n, sizeof *a, ints); }
void sl_sortfloats(float *a, int n) { qsort(a, n, sizeof *a, floats); }
void sl_sortdoubles(double *a, int n) { qsort(a, n, sizeof *a, doubles); }
void sl_sortstrings(char **a, int n) { qsort(a, n, sizeof *a, texts); }
int sl_searchints(const int *a, int n, int x) {
    const int *p = bsearch(&x, a, n, sizeof *a, ints);
    return p ? (int)(p - a) : -1;
}
int sl_searchstrings(char **a, int n, const char *x) {
    char **p = bsearch(&x, a, n, sizeof *a, texts);
    return p ? (int)(p - a) : -1;
}
