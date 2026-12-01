package main

func hashString(s string, seed uint64) uint64 {
	h := uint64(14695981039346656037) ^ (seed * 0x9e3779b97f4a7c15)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	return h
}

type HashEntry struct {
	key, value string
	used       bool
}

type ChainHash struct {
	table    Array[ForwardList[HashEntry]]
	attempts uint64
}

func newChainHash(capacity int) *ChainHash {
	if capacity < 1 {
		capacity = 1
	}
	h := &ChainHash{}
	for i := 0; i < capacity; i++ {
		h.table.MPush(ForwardList[HashEntry]{})
	}
	return h
}
func (h *ChainHash) index(key string) int { return int(hashString(key, 0) % uint64(h.table.MLen())) }
func (h *ChainHash) Set(key, value string) {
	list := &h.table.data[h.index(key)]
	for cur := list.head; cur != nil; cur = cur.next {
		h.attempts++
		if cur.value.key == key {
			cur.value.value = value
			return
		}
	}
	list.FPushFront(HashEntry{key, value, true})
}
func (h *ChainHash) Get(key string) (string, bool) {
	for cur := h.table.data[h.index(key)].head; cur != nil; cur = cur.next {
		h.attempts++
		if cur.value.key == key {
			return cur.value.value, true
		}
	}
	return "", false
}
func (h *ChainHash) Del(key string) bool {
	list := &h.table.data[h.index(key)]
	var prev *FNode[HashEntry]
	for cur := list.head; cur != nil; cur = cur.next {
		if cur.value.key == key {
			if prev == nil {
				_ = list.FDelFront()
			} else {
				prev.next = cur.next
			}
			return true
		}
		prev = cur
	}
	return false
}

type StringSet struct {
	items *ChainHash
	size  int
}

func newStringSet(capacity int) *StringSet { return &StringSet{items: newChainHash(capacity)} }
func (s *StringSet) Add(key string) {
	if !s.Contains(key) {
		s.items.Set(key, "1")
		s.size++
	}
}
func (s *StringSet) Del(key string) {
	if s.items.Del(key) {
		s.size--
	}
}
func (s *StringSet) Contains(key string) bool { _, ok := s.items.Get(key); return ok }

type CuckooHash struct {
	t1, t2                                          Array[HashEntry]
	seed1, seed2                                    uint64
	attempts, displacements, rebuilds, lookupChecks uint64
	size                                            int
}

func newCuckooHash(capacity int) *CuckooHash {
	if capacity < 2 {
		capacity = 2
	}
	h := &CuckooHash{seed1: 1, seed2: 2}
	h.initTables(capacity)
	return h
}
func (h *CuckooHash) initTables(capacity int) {
	h.t1.data = nil
	h.t2.data = nil
	for i := 0; i < capacity; i++ {
		h.t1.MPush(HashEntry{})
		h.t2.MPush(HashEntry{})
	}
}
func (h *CuckooHash) h1(key string) int { return int(hashString(key, h.seed1) % uint64(h.t1.MLen())) }
func (h *CuckooHash) h2(key string) int { return int(hashString(key, h.seed2) % uint64(h.t2.MLen())) }
func (h *CuckooHash) find(key string) *HashEntry {
	a := &h.t1.data[h.h1(key)]
	h.lookupChecks++
	if a.used && a.key == key {
		return a
	}
	b := &h.t2.data[h.h2(key)]
	h.lookupChecks++
	if b.used && b.key == key {
		return b
	}
	return nil
}
func (h *CuckooHash) Get(key string) (string, bool) {
	entry := h.find(key)
	if entry == nil {
		return "", false
	}
	return entry.value, true
}
func (h *CuckooHash) place(current *HashEntry) bool {
	first := true
	for i := 0; i < 2*h.t1.MLen(); i++ {
		h.attempts++
		var slot *HashEntry
		if first {
			slot = &h.t1.data[h.h1(current.key)]
		} else {
			slot = &h.t2.data[h.h2(current.key)]
		}
		if !slot.used {
			*slot = *current
			return true
		}
		h.displacements++
		*slot, *current = *current, *slot
		first = !first
	}
	return false
}
func (h *CuckooHash) collect() Array[HashEntry] {
	var entries Array[HashEntry]
	for i := 0; i < h.t1.MLen(); i++ {
		if h.t1.data[i].used {
			entries.MPush(h.t1.data[i])
		}
		if h.t2.data[i].used {
			entries.MPush(h.t2.data[i])
		}
	}
	return entries
}
func (h *CuckooHash) rebuild(entries Array[HashEntry], capacity int) {
	failures := 0
	for {
		h.rebuilds++
		h.seed1 += 2
		h.seed2 += 2
		h.initTables(capacity)
		ok := true
		for i := 0; i < entries.MLen(); i++ {
			current := entries.data[i]
			if !h.place(&current) {
				ok = false
				break
			}
		}
		if ok {
			return
		}
		failures++
		if failures%3 == 0 {
			capacity *= 2
		}
	}
}
func (h *CuckooHash) Set(key, value string) {
	if entry := h.find(key); entry != nil {
		entry.value = value
		return
	}
	current := HashEntry{key, value, true}
	if float64(h.size+1) > float64(h.t1.MLen())*0.9 {
		entries := h.collect()
		entries.MPush(current)
		h.rebuild(entries, h.t1.MLen()*2)
	} else if !h.place(&current) {
		entries := h.collect()
		entries.MPush(current)
		h.rebuild(entries, h.t1.MLen())
	}
	h.size++
}
func (h *CuckooHash) Del(key string) bool {
	entry := h.find(key)
	if entry == nil {
		return false
	}
	*entry = HashEntry{}
	h.size--
	return true
}

type HashTable interface {
	Set(string, string)
	Get(string) (string, bool)
}

func checkIsomorphic(a, b string, forward, backward HashTable) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		x, y := a[i:i+1], b[i:i+1]
		if value, ok := forward.Get(x); ok && value != y {
			return false
		}
		if value, ok := backward.Get(y); ok && value != x {
			return false
		}
		forward.Set(x, y)
		backward.Set(y, x)
	}
	return true
}
func isomorphicChain(a, b string) bool {
	return checkIsomorphic(a, b, newChainHash(101), newChainHash(101))
}
func isomorphicCuckoo(a, b string) bool {
	return checkIsomorphic(a, b, newCuckooHash(16), newCuckooHash(16))
}
