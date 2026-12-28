#include <cstdio>
#include <unordered_map>
int main() {
    std::unordered_map<int, int> m;
    for (int i = 0; i < 2000000; i++) m[(int)(((unsigned)i * 7919u)) % 500000] += 1;
    int sum = 0;
    for (int i = 0; i < 2000000; i++) {
        auto it = m.find(i % 1000000);
        if (it != m.end()) sum += it->second;
    }
    std::printf("%d %d\n", (int)m.size(), sum);
}
