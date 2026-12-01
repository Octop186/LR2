#include "hash.h"
#include <algorithm>
using namespace std;

uint64_t hashString(const string& s, uint64_t seed) {
    uint64_t h = 14695981039346656037ULL ^ (seed * 0x9e3779b97f4a7c15ULL);
    for (unsigned char c : s) {
        h ^= c;
        h *= 1099511628211ULL;
    }
    h ^= h >> 33;
    h *= 0xff51afd7ed558ccdULL;
    h ^= h >> 33;
    return h;
}

ChainHash::ChainHash(int capacity) {
    table.Init();
    for (int i = 0; i < max(1, capacity); ++i)
        table.MPush(ForwardList<HashEntry>{});
}

ChainHash::~ChainHash() {
    for (int i = 0; i < table.size; ++i)
        table.data[i].clear();
    table.clear();
}

int ChainHash::index(const string& key) const {
    return hashString(key) % table.size;
}

void ChainHash::set(const string& key, const string& value) {
    auto& list = table.data[index(key)];
    for (auto* cur = list.head; cur; cur = cur->next) {
        ++attempts;
        if (cur->value.key == key) {
            cur->value.value = value;
            return;
        }
    }
    list.FPushFront(HashEntry{key, value, true});
}

optional<string> ChainHash::get(const string& key) {
    for (auto* cur = table.data[index(key)].head; cur; cur = cur->next) {
        ++attempts;
        if (cur->value.key == key) {
            return cur->value.value;
        }
    }
    return nullopt;
}

bool ChainHash::del(const string& key) {
    auto& list = table.data[index(key)];
    Node<HashEntry>* prev = nullptr;
    for (auto* cur = list.head; cur; cur = cur->next) {
        if (cur->value.key == key) {
            if (!prev)
                list.FDelFront();
            else {
                prev->next = cur->next;
                delete cur;
            }
            return true;
        }
        prev = cur;
    }
    return false;
}

void StringSet::add(const string& key) {
    if (!contains(key)) {
        items.set(key, "1");
        ++size;
    }
}

void StringSet::del(const string& key) {
    if (items.del(key)) --size;
}

bool StringSet::contains(const string& key) {
    return items.get(key).has_value();
}

CuckooHash::CuckooHash(int capacity) {
    initTables(max(2, capacity));
}

CuckooHash::~CuckooHash() {
    t1.clear();
    t2.clear();
}

void CuckooHash::initTables(int capacity) {
    t1.Init();
    t2.Init();
    for (int i = 0; i < capacity; ++i) {
        t1.MPush(HashEntry{});
        t2.MPush(HashEntry{});
    }
}

int CuckooHash::h1(const string& key) const {
    return hashString(key, seed1) % t1.size;
}

int CuckooHash::h2(const string& key) const {
    return hashString(key, seed2) % t2.size;
}

HashEntry* CuckooHash::find(const string& key) {
    HashEntry& a = t1.data[h1(key)];
    ++lookupChecks;
    if (a.used && a.key == key) return &a;
    HashEntry& b = t2.data[h2(key)];
    ++lookupChecks;
    if (b.used && b.key == key) return &b;
    return nullptr;
}

optional<string> CuckooHash::get(const string& key) {
    auto* entry = find(key);
    if (!entry) return nullopt;
    return entry->value;
}

bool CuckooHash::place(HashEntry& current) {
    bool first = true;
    for (int i = 0; i < 2 * t1.size; ++i) {
        ++attempts;
        HashEntry& slot = first ? t1.data[h1(current.key)] : t2.data[h2(current.key)];
        if (!slot.used) {
            slot = current;
            return true;
        }
        ++displacements;
        swap(slot, current);
        first = !first;
    }
    return false;
}

void CuckooHash::collect(Array<HashEntry>& entries) {
    for (int i = 0; i < t1.size; ++i) {
        if (t1.data[i].used) entries.MPush(t1.data[i]);
        if (t2.data[i].used) entries.MPush(t2.data[i]);
    }
}

void CuckooHash::rebuild(Array<HashEntry>& entries, int capacity) {
    int failures = 0;
    while (true) {
        ++rebuilds;
        seed1 += 2;
        seed2 += 2;
        t1.clear();
        t2.clear();
        initTables(capacity);
        bool ok = true;
        for (int i = 0; i < entries.size; ++i) {
            HashEntry current = entries.data[i];
            if (!place(current)) {
                ok = false;
                break;
            }
        }
        if (ok) return;
        if (++failures % 3 == 0) capacity *= 2;
    }
}

void CuckooHash::set(const string& key, const string& value) {
    if (auto* entry = find(key)) {
        entry->value = value;
        return;
    }
    HashEntry current{key, value, true};
    if (size + 1 > t1.size * 0.9) {
        Array<HashEntry> entries;
        entries.Init();
        collect(entries);
        entries.MPush(current);
        rebuild(entries, t1.size * 2);
        entries.clear();
    } else if (!place(current)) {
        Array<HashEntry> entries;
        entries.Init();
        collect(entries);
        entries.MPush(current);
        rebuild(entries, t1.size);
        entries.clear();
    }
    ++size;
}

bool CuckooHash::del(const string& key) {
    auto* entry = find(key);
    if (!entry) return false;
    *entry = HashEntry{};
    --size;
    return true;
}

template <typename Table>
bool checkIsomorphic(const string& a, const string& b) {
    if (a.size() != b.size()) return false;
    Table forward, backward;
    for (size_t i = 0; i < a.size(); ++i) {
        string x(1, a[i]), y(1, b[i]);
        auto first = forward.get(x);
        auto second = backward.get(y);
        if (first && *first != y) return false;
        if (second && *second != x) return false;
        forward.set(x, y);
        backward.set(y, x);
    }
    return true;
}

bool isomorphicChain(const string& a, const string& b) {
    return checkIsomorphic<ChainHash>(a, b);
}

bool isomorphicCuckoo(const string& a, const string& b) {
    return checkIsomorphic<CuckooHash>(a, b);
}
