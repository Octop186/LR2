#pragma once
#include "structures.h"
#include <string>
#include <cstdint>
#include <optional>
using namespace std;

uint64_t hashString(const string& s, uint64_t seed = 0);

struct HashEntry {
    string key;
    string value;
    bool used = false;
};

struct ChainHash {
    Array<ForwardList<HashEntry>> table;
    uint64_t attempts = 0;
    explicit ChainHash(int capacity = 101);
    ~ChainHash();
    ChainHash(const ChainHash&) = delete;
    ChainHash& operator=(const ChainHash&) = delete;
    int index(const string& key) const;
    void set(const string& key, const string& value);
    optional<string> get(const string& key);
    bool del(const string& key);
};

struct StringSet {
    ChainHash items;
    int size = 0;
    explicit StringSet(int capacity = 101) : items(capacity) {}
    void add(const string& key);
    void del(const string& key);
    bool contains(const string& key);
};

struct CuckooHash {
    Array<HashEntry> t1, t2;
    uint64_t seed1 = 1, seed2 = 2;
    uint64_t attempts = 0, displacements = 0, rebuilds = 0, lookupChecks = 0;
    int size = 0;
    explicit CuckooHash(int capacity = 16);
    ~CuckooHash();
    CuckooHash(const CuckooHash&) = delete;
    CuckooHash& operator=(const CuckooHash&) = delete;
    void initTables(int capacity);
    int h1(const string& key) const;
    int h2(const string& key) const;
    HashEntry* find(const string& key);
    optional<string> get(const string& key);
    void set(const string& key, const string& value);
    bool del(const string& key);
    bool place(HashEntry& current);
    void collect(Array<HashEntry>& entries);
    void rebuild(Array<HashEntry>& entries, int capacity);
};

bool isomorphicChain(const string& a, const string& b);
bool isomorphicCuckoo(const string& a, const string& b);
