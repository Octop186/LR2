#include "task1.h"
#include "structures.h"
#include <iostream>
using namespace std;

void task1() {
    int n, m;
    if (!(cin >> n >> m) || n <= 0 || m < 0) {
        cout << "ОШИБКА: ожидалось n > 0, m >= 0" << endl;
        return;
    }
    Array<ForwardList<int>> graph;
    Array<bool> used;
    graph.Init();
    used.Init();
    for (int i = 0; i < n; ++i) {
        graph.MPush(ForwardList<int>{});
        used.MPush(false);
    }
    bool valid = true;
    for (int i = 0; i < m; ++i) {
        int a, b;
        if (!(cin >> a >> b) || a < 1 || a > n || b < 1 || b > n) {
            valid = false;
            break;
        }
        graph.data[a-1].FPushFront(b-1);
        graph.data[b-1].FPushFront(a-1);
    }
    int start;
    if (valid && cin >> start && start >= 1 && start <= n) {
        Stack<int> st;
        st.SPush(start-1);
        while (!st.SEmpty()) {
            int v = st.STop();
            st.SPop();
            if (used.data[v]) continue;
            used.data[v] = true;
            cout << v+1 << ' ';
            for (auto* cur = graph.data[v].head; cur; cur = cur->next)
                if (!used.data[cur->value]) st.SPush(cur->value);
        }
        cout << endl;
    } else cout << "ОШИБКА: неверное ребро или стартовая вершина" << endl;
    for (int i = 0; i < n; ++i) graph.data[i].clear();
    graph.clear();
    used.clear();
}
