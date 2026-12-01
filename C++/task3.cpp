#include "task3.h"
#include "task2.h"
#include <iostream>
using namespace std;

void task3() {
    int n;
    if (!(cin >> n) || n < 0) { cout << "ОШИБКА: неверное n" << endl; return; }
    StringSet positions(n);
    for (int i = 0; i < n; ++i) {
        int a, b;
        if (!(cin >> a >> b)) { cout << "ОШИБКА: ожидались a b" << endl; return; }
        if (a >= 0 && a < n && b >= 0 && b == n - 1 - a)
            positions.add(to_string(a) + ":" + to_string(b));
    }
    cout << positions.size << endl;
}
