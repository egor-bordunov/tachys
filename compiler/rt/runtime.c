// runtime: Steuerung von Collector und Threads.
#include <unistd.h>
#include "mem.h"

extern int tachys_threads;
static int disabled;

void rt_gcoff(void) { if (!disabled) { GC_disable(); disabled = 1; } }
void rt_gcon(void) {
    if (disabled) { GC_enable(); disabled = 0; }
#ifdef TACHYS_GC_OFF
    else GC_enable(); // in tachys.mod ausgeschaltet
#endif
}
void rt_collect(void) { GC_gcollect(); }
void rt_limit(long long bytes) { GC_set_max_heap_size(bytes > 0 ? (GC_word)bytes : 0); }
long long rt_used(void) { return (long long)(GC_get_heap_size() - GC_get_free_bytes()); }
long long rt_heap(void) { return (long long)GC_get_heap_size(); }
long long rt_total(void) { return (long long)GC_get_total_bytes(); }
int rt_collections(void) { return (int)GC_get_gc_no(); }
int rt_numcpu(void) { return (int)sysconf(_SC_NPROCESSORS_ONLN); }
void rt_setthreads(int n) { tachys_threads = n < 0 ? 0 : n; }
