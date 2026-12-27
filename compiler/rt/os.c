// os: Argumente, Umgebung, Dateisystem, Prozess.
#define _XOPEN_SOURCE 700
#define _DEFAULT_SOURCE
#define _DARWIN_C_SOURCE
#include <dirent.h>
#include <errno.h>
#include <ftw.h>
#include <limits.h>
#include <stdio.h>
#include <sys/stat.h>
#include <unistd.h>
#include "mem.h"
#ifdef __APPLE__
#include <crt_externs.h>
#include <mach-o/dyld.h>
#define ENVIRON (*_NSGetEnviron())
#else
extern char **environ;
#define ENVIRON environ
static int saved_argc;
static char **saved_argv;
// glibc übergibt argc und argv auch an Konstruktoren.
__attribute__((constructor)) static void save_args(int argc, char **argv) {
    saved_argc = argc;
    saved_argv = argv;
}
#endif

static char *copy(const char *s) {
    if (!s) s = "";
    char *r = STR_ALLOC(strlen(s) + 1);
    strcpy(r, s);
    return r;
}

typedef struct { char **items; int len, cap; } list;
static void push(list *l, const char *s) {
    if (l->len == l->cap) {
        l->cap = l->cap ? l->cap * 2 : 8;
        char **bigger = ALLOC(sizeof *bigger * l->cap);
        if (l->len) memcpy(bigger, l->items, sizeof *bigger * l->len);
        l->items = bigger;
    }
    l->items[l->len++] = copy(s);
}

char **os_args(int *len) {
    list l = {ALLOC(sizeof(char *)), 0, 0};
#ifdef __APPLE__
    int argc = *_NSGetArgc();
    char **argv = *_NSGetArgv();
#else
    int argc = saved_argc;
    char **argv = saved_argv;
#endif
    for (int i = 0; i < argc; i++) push(&l, argv[i]);
    *len = l.len;
    return l.items;
}

void os_exit(int code) { exit(code); }
char *os_error(void) { return copy(errno ? strerror(errno) : ""); }

char *os_getenv(const char *k) { return copy(getenv(k)); }
int os_hasenv(const char *k) { return getenv(k) != 0; }
int os_setenv(const char *k, const char *v) { return setenv(k, v, 1) == 0; }
int os_unsetenv(const char *k) { return unsetenv(k) == 0; }
void os_clearenv(void) {
    while (ENVIRON && *ENVIRON) {
        size_t n = strcspn(*ENVIRON, "=");
        char *name = copy(*ENVIRON);
        name[n] = 0;
        if (unsetenv(name)) break;
    }
}
char **os_environ(int *len) {
    list l = {ALLOC(sizeof(char *)), 0, 0};
    for (char **e = ENVIRON; e && *e; e++) push(&l, *e);
    *len = l.len;
    return l.items;
}
// ersetzt $NAME und ${NAME}
char *os_expandenv(const char *s) {
    size_t len = 0, cap = strlen(s) + 64;
    char *r = STR_ALLOC(cap);
    while (*s) {
        const char *add = s;
        size_t n = 1, used = 1;
        if (*s == '$') {
            const char *p = s + 1;
            int brace = *p == '{';
            p += brace;
            size_t k = strspn(p, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_");
            if (k && (!brace || p[k] == '}')) {
                char *name = copy(p);
                name[k] = 0;
                add = getenv(name);
                if (!add) add = "";
                n = strlen(add);
                used = (size_t)(p - s) + k + brace;
            }
        }
        if (len + n + 1 > cap) {
            cap = (len + n + 1) * 2;
            char *t = STR_ALLOC(cap);
            memcpy(t, r, len);
            r = t;
        }
        memcpy(r + len, add, n);
        len += n;
        s += used;
    }
    r[len] = 0;
    return r;
}

char *os_readfile(const char *name) {
    errno = 0;
    FILE *f = fopen(name, "rb");
    if (!f) return copy("");
    size_t len = 0, cap = 4096, n;
    char *r = STR_ALLOC(cap);
    while ((n = fread(r + len, 1, cap - len - 1, f)) > 0) {
        len += n;
        if (cap - len < 2) {
            char *t = STR_ALLOC(cap *= 2);
            memcpy(t, r, len);
            r = t;
        }
    }
    r[len] = 0;
    fclose(f);
    return r;
}
static int put(const char *name, const char *data, const char *mode) {
    errno = 0;
    FILE *f = fopen(name, mode);
    if (!f) return 0;
    int ok = fputs(data, f) >= 0;
    return fclose(f) == 0 && ok;
}
int os_writefile(const char *n, const char *d) { return put(n, d, "w"); }
int os_appendfile(const char *n, const char *d) { return put(n, d, "a"); }

static int by_name(const void *a, const void *b) { return strcmp(*(char *const *)a, *(char *const *)b); }
char **os_readdir(const char *name, int *len) {
    list l = {ALLOC(sizeof(char *)), 0, 0};
    errno = 0;
    DIR *d = opendir(name);
    for (struct dirent *e; d && (e = readdir(d));)
        if (strcmp(e->d_name, ".") && strcmp(e->d_name, "..")) push(&l, e->d_name);
    if (d) closedir(d);
    if (l.len) qsort(l.items, l.len, sizeof *l.items, by_name);
    *len = l.len;
    return l.items;
}
int os_exists(const char *n) { struct stat s; return stat(n, &s) == 0; }
int os_isdir(const char *n) { struct stat s; return stat(n, &s) == 0 && S_ISDIR(s.st_mode); }
long long os_size(const char *n) { struct stat s; return stat(n, &s) == 0 ? (long long)s.st_size : -1; }
int os_mkdir(const char *n) { return mkdir(n, 0755) == 0; }
int os_mkdirall(const char *path) {
    char *p = copy(path);
    for (char *s = p + 1; *p && *s; s++)
        if (*s == '/') {
            *s = 0;
            mkdir(p, 0755);
            *s = '/';
        }
    return mkdir(p, 0755) == 0 || os_isdir(p);
}
int os_remove(const char *n) { return remove(n) == 0; }
static int drop(const char *p, const struct stat *s, int flag, struct FTW *f) {
    (void)s; (void)flag; (void)f;
    return remove(p);
}
// Folgt keinen Verknüpfungen (FTW_PHYS).
int os_removeall(const char *p) {
    struct stat s;
    if (lstat(p, &s)) return errno == ENOENT;
    return nftw(p, drop, 32, FTW_DEPTH | FTW_PHYS) == 0;
}
int os_rename(const char *a, const char *b) { return rename(a, b) == 0; }
int os_chmod(const char *n, int mode) { return chmod(n, mode) == 0; }
int os_chown(const char *n, int u, int g) { return chown(n, u, g) == 0; }
int os_lchown(const char *n, int u, int g) { return lchown(n, u, g) == 0; }
int os_link(const char *a, const char *b) { return link(a, b) == 0; }
int os_symlink(const char *a, const char *b) { return symlink(a, b) == 0; }
char *os_readlink(const char *n) {
    char b[PATH_MAX];
    ssize_t k = readlink(n, b, sizeof b - 1);
    b[k < 0 ? 0 : k] = 0;
    return copy(b);
}
int os_truncate(const char *n, long long size) { return truncate(n, size) == 0; }

int os_chdir(const char *d) { return chdir(d) == 0; }
char *os_getwd(void) { char b[PATH_MAX]; return copy(getcwd(b, sizeof b)); }
char *os_tempdir(void) { const char *t = getenv("TMPDIR"); return copy(t && *t ? t : "/tmp"); }
char *os_home(void) { return copy(getenv("HOME")); }
char *os_executable(void) {
    char b[PATH_MAX] = {0};
#ifdef __APPLE__
    uint32_t n = sizeof b;
    if (_NSGetExecutablePath(b, &n)) b[0] = 0;
#else
    ssize_t k = readlink("/proc/self/exe", b, sizeof b - 1);
    b[k < 0 ? 0 : k] = 0;
#endif
    return copy(b);
}
char *os_hostname(void) {
    char b[256] = {0};
    gethostname(b, sizeof b - 1);
    return copy(b);
}
static char *pattern(const char *dir, const char *prefix) {
    char *d = *dir ? copy(dir) : os_tempdir();
    size_t n = strlen(d) + strlen(prefix) + 9;
    char *p = STR_ALLOC(n);
    snprintf(p, n, "%s/%sXXXXXX", d, prefix);
    return p;
}
char *os_createtemp(const char *dir, const char *prefix) {
    char *p = pattern(dir, prefix);
    int fd = mkstemp(p);
    if (fd < 0) return copy("");
    close(fd);
    return p;
}
char *os_mkdirtemp(const char *dir, const char *prefix) {
    char *p = pattern(dir, prefix);
    return mkdtemp(p) ? p : copy("");
}

int os_getpid(void) { return getpid(); }
int os_getppid(void) { return getppid(); }
int os_getuid(void) { return getuid(); }
int os_geteuid(void) { return geteuid(); }
int os_getgid(void) { return getgid(); }
int os_getegid(void) { return getegid(); }
int os_getpagesize(void) { return (int)sysconf(_SC_PAGESIZE); }
