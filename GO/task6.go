package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"time"
)

func task6(in io.Reader, out io.Writer) {
	reader := bufio.NewReader(in)
	var n int
	if _, err := fmt.Fscan(reader, &n); err != nil || n < 0 {
		fmt.Fprintln(out, "ОШИБКА: неверное n")
		return
	}
	chain, cuckoo := newChainHash(101), newCuckooHash(16)
	for i := 0; i < n; i++ {
		var key, value string
		if _, err := fmt.Fscan(reader, &key, &value); err != nil {
			fmt.Fprintln(out, "ОШИБКА: ожидается ключ и значение")
			return
		}
		chain.Set(key, value)
		cuckoo.Set(key, value)
	}
	var key, a, b string
	if _, err := fmt.Fscan(reader, &key, &a, &b); err != nil {
		fmt.Fprintln(out, "ОШИБКА: ожидается ключ и две строки")
		return
	}
	if value, ok := chain.Get(key); ok {
		fmt.Fprintln(out, "Chain:", value)
	} else {
		fmt.Fprintln(out, "Chain: NOT FOUND")
	}
	if value, ok := cuckoo.Get(key); ok {
		fmt.Fprintln(out, "Cuckoo:", value)
	} else {
		fmt.Fprintln(out, "Cuckoo: NOT FOUND")
	}
	if isomorphicChain(a, b) {
		fmt.Fprintln(out, "Chain isomorphic: YES")
	} else {
		fmt.Fprintln(out, "Chain isomorphic: NO")
	}
	if isomorphicCuckoo(a, b) {
		fmt.Fprintln(out, "Cuckoo isomorphic: YES")
	} else {
		fmt.Fprintln(out, "Cuckoo isomorphic: NO")
	}
	fmt.Fprintln(out, "\nЭмпирический анализ (мкс, суммарное время)")
	fmt.Fprintln(out, "N\tChain insert\tChain find\tChain comparisons\tCuckoo insert\tCuckoo find\tCuckoo placements\tDisplacements\tRebuilds")
	var sizes Array[int]
	sizes.MPush(100)
	sizes.MPush(1000)
	sizes.MPush(5000)
	for _, count := range sizes.data {
		var entries Array[HashEntry]
		for i := 0; i < count; i++ {
			entries.MPush(HashEntry{"key_" + strconv.Itoa(i), strconv.Itoa(i), true})
		}
		ch, ck := newChainHash(4*count), newCuckooHash(2*count)
		start := time.Now()
		for _, e := range entries.data {
			ch.Set(e.key, e.value)
		}
		ci := time.Since(start).Microseconds()
		ch.attempts = 0
		start = time.Now()
		found1, found2 := 0, 0
		for _, e := range entries.data {
			if value, ok := ch.Get(e.key); ok && value == e.value {
				found1++
			}
		}
		cf := time.Since(start).Microseconds()
		start = time.Now()
		for _, e := range entries.data {
			ck.Set(e.key, e.value)
		}
		ki := time.Since(start).Microseconds()
		start = time.Now()
		for _, e := range entries.data {
			if value, ok := ck.Get(e.key); ok && value == e.value {
				found2++
			}
		}
		kf := time.Since(start).Microseconds()
		fmt.Fprintf(out, "%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", count, ci, cf, ch.attempts, ki, kf, ck.attempts, ck.displacements, ck.rebuilds)
		if found1 != count || found2 != count {
			fmt.Fprintln(out, "ОШИБКА: потеря данных")
		}
	}
}
