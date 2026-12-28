#include <cstdio>
#include <memory>
struct Node { std::unique_ptr<Node> l, r; };
static std::unique_ptr<Node> tree(int d) {
    auto n = std::make_unique<Node>();
    if (d > 0) { n->l = tree(d - 1); n->r = tree(d - 1); }
    return n;
}
static int count(const Node *n) { return n ? 1 + count(n->l.get()) + count(n->r.get()) : 0; }
int main() {
    int sum = 0;
    for (int i = 0; i < 100; i++) sum += count(tree(16).get());
    std::printf("%d\n", sum);
}
