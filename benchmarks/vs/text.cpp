#include <cctype>
#include <cstdio>
#include <string>
int main() {
    int sum = 0;
    for (int i = 0; i < 300000; i++) {
        std::string s = "eintrag-" + std::to_string(i) + ";wert";
        std::string up = s;
        for (char &c : up) c = (char)std::toupper((unsigned char)c);
        sum += (int)up.size() + (int)s.find(';');
    }
    std::printf("%d\n", sum);
}
