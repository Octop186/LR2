#include "task6.h"
#include "hash.h"
#include <chrono>
#include <iostream>
using namespace std;
using Clock = chrono::steady_clock;

void task6() {
    int n;
    if (!(cin >> n) || n < 0) { cout << "ОШИБКА: неверное n" << endl; return; }
    ChainHash chain;
    CuckooHash cuckoo;
    for (int i = 0; i < n; ++i) {
        string key, value;
        if (!(cin >> key >> value)) { cout << "ОШИБКА: ожидается ключ и значение" << endl; return; }
        chain.set(key, value);
        cuckoo.set(key, value);
    }
    string key, a, b;
    if (!(cin >> key >> a >> b)) { cout << "ОШИБКА: ожидается ключ и две строки" << endl; return; }
    if (auto value = chain.get(key)) cout << "Chain: " << *value << endl;
    else cout << "Chain: NOT FOUND" << endl;
    if (auto value = cuckoo.get(key)) cout << "Cuckoo: " << *value << endl;
    else cout << "Cuckoo: NOT FOUND" << endl;
    cout << "Chain isomorphic: " << (isomorphicChain(a,b) ? "YES" : "NO") << endl;
    cout << "Cuckoo isomorphic: " << (isomorphicCuckoo(a,b) ? "YES" : "NO") << endl;

    cout << "\nЭмпирический анализ (мкс, суммарное время)\n";
    cout << "N\tChain insert\tChain find\tChain comparisons\tCuckoo insert\tCuckoo find\tCuckoo placements\tDisplacements\tRebuilds\n";
    Array<int> sizes;
    sizes.Init();
    sizes.MPush(100); sizes.MPush(1000); sizes.MPush(5000);
    for (int i = 0; i < sizes.size; ++i) {
        int count = sizes.data[i];
        Array<HashEntry> entries;
        entries.Init();
        for (int j = 0; j < count; ++j)
            entries.MPush(HashEntry{"key_" + to_string(j), to_string(j), true});
        ChainHash ch(4*count);
        CuckooHash ck(2*count);
        auto start = Clock::now();
        for (int j = 0; j < count; ++j) ch.set(entries.data[j].key, entries.data[j].value);
        auto ci = chrono::duration_cast<chrono::microseconds>(Clock::now()-start).count();
        ch.attempts = 0;
        start = Clock::now();
        int found1 = 0, found2 = 0;
        for (int j = 0; j < count; ++j)
            if (ch.get(entries.data[j].key) == entries.data[j].value) ++found1;
        auto cf = chrono::duration_cast<chrono::microseconds>(Clock::now()-start).count();
        start = Clock::now();
        for (int j = 0; j < count; ++j) ck.set(entries.data[j].key,entries.data[j].value);
        auto ki = chrono::duration_cast<chrono::microseconds>(Clock::now()-start).count();
        start = Clock::now();
        for (int j = 0; j < count; ++j)
            if (ck.get(entries.data[j].key) == entries.data[j].value) ++found2;
        auto kf = chrono::duration_cast<chrono::microseconds>(Clock::now()-start).count();
        cout << count << '\t' << ci << '\t' << cf << '\t' << ch.attempts << '\t' << ki << '\t' << kf << '\t' << ck.attempts << '\t' << ck.displacements << '\t' << ck.rebuilds << endl;
        if (found1 != count || found2 != count) cout << "ОШИБКА: потеря данных" << endl;
        entries.clear();
    }
    sizes.clear();
}
