#include "task4.h"
#include "array.h"
#include <iostream>
using namespace std;

void task4() {
    Array<int> count;
    count.Init();
    for (int i = 0; i < 256; ++i) count.MPush(0);
    char c;
    while (cin.get(c)) {
        unsigned char x = static_cast<unsigned char>(c);
        if (x != ' ' && x != '\n' && x != '\r')
            count.MSetInd(x, count.MGet(x) + 1);
    }
    int mx = 0;
    for (int i = 0; i < count.MLen(); ++i)
        if (count.MGet(i) > mx) mx = count.MGet(i);
    for (int row = mx; row > 0; --row) {
        for (int i = 0; i < count.MLen(); ++i)
            if (count.MGet(i) > 0) cout << (count.MGet(i) >= row ? '#' : ' ');
        cout << endl;
    }
    for (int i = 0; i < count.MLen(); ++i)
        if (count.MGet(i) > 0) cout << static_cast<char>(i);
    cout << endl;
    count.clear();
}
