#include "task7.h"
#include "array.h"
#include <iostream>
#include <string>
using namespace std;

struct CacheItem { int key, value, freq, last; };
struct LFUCache {
    Array<CacheItem> data;
    int capacity, timer = 0;
    LFUCache(int cap) : capacity(cap) { data.Init(); }
    ~LFUCache() { data.clear(); }
    int find(int key) const {
        for (int i = 0; i < data.size; ++i)
            if (data.data[i].key == key) return i;
        return -1;
    }
    int get(int key) {
        int idx = find(key);
        if (idx == -1) return -1;
        ++data.data[idx].freq;
        data.data[idx].last = ++timer;
        return data.data[idx].value;
    }
    void set(int key, int value) {
        if (capacity <= 0) return;
        int idx = find(key);
        if (idx != -1) {
            data.data[idx].value = value;
            ++data.data[idx].freq;
            data.data[idx].last = ++timer;
            return;
        }
        if (data.size == capacity) {
            int del = 0;
            for (int i = 1; i < data.size; ++i)
                if (data.data[i].freq < data.data[del].freq ||
                    (data.data[i].freq == data.data[del].freq && data.data[i].last < data.data[del].last)) del = i;
            data.MDelInd(del);
        }
        data.MPush(CacheItem{key,value,1,++timer});
    }
};

void task7() {
    int cap, q;
    if (!(cin >> cap >> q) || cap < 0 || q < 0) { cout << "ОШИБКА: неверные cap q" << endl; return; }
    LFUCache cache(cap);
    for (int i = 0; i < q; ++i) {
        string op;
        int x, y;
        if (!(cin >> op >> x)) { cout << "ОШИБКА: неверный запрос" << endl; return; }
        if (op == "SET" && cin >> y) cache.set(x,y);
        else if (op == "GET") cout << cache.get(x) << endl;
        else { cout << "ОШИБКА: неверный запрос" << endl; return; }
    }
}
