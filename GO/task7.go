package main

import (
	"bufio"
	"fmt"
	"io"
)

type CacheItem struct{ key, value, freq, last int }
type LFUCache struct {
	data            Array[CacheItem]
	capacity, timer int
}

func newLFUCache(capacity int) *LFUCache { return &LFUCache{capacity: capacity} }
func (c *LFUCache) find(key int) int {
	for i, item := range c.data.data {
		if item.key == key {
			return i
		}
	}
	return -1
}
func (c *LFUCache) get(key int) int {
	i := c.find(key)
	if i < 0 {
		return -1
	}
	c.timer++
	c.data.data[i].freq++
	c.data.data[i].last = c.timer
	return c.data.data[i].value
}
func (c *LFUCache) set(key, value int) {
	if c.capacity <= 0 {
		return
	}
	i := c.find(key)
	if i >= 0 {
		c.timer++
		c.data.data[i].value = value
		c.data.data[i].freq++
		c.data.data[i].last = c.timer
		return
	}
	if c.data.MLen() == c.capacity {
		del := 0
		for i := 1; i < c.data.MLen(); i++ {
			cur, target := c.data.data[i], c.data.data[del]
			if cur.freq < target.freq || (cur.freq == target.freq && cur.last < target.last) {
				del = i
			}
		}
		c.data.MDelInd(del)
	}
	c.timer++
	c.data.MPush(CacheItem{key, value, 1, c.timer})
}
func task7(in io.Reader, out io.Writer) {
	reader := bufio.NewReader(in)
	var cap, q int
	if _, err := fmt.Fscan(reader, &cap, &q); err != nil || cap < 0 || q < 0 {
		fmt.Fprintln(out, "ОШИБКА: неверные cap q")
		return
	}
	cache := newLFUCache(cap)
	for i := 0; i < q; i++ {
		var op string
		var key, value int
		if _, err := fmt.Fscan(reader, &op, &key); err != nil {
			fmt.Fprintln(out, "ОШИБКА: неверный запрос")
			return
		}
		if op == "SET" {
			if _, err := fmt.Fscan(reader, &value); err != nil {
				fmt.Fprintln(out, "ОШИБКА: неверный запрос")
				return
			}
			cache.set(key, value)
		} else if op == "GET" {
			fmt.Fprintln(out, cache.get(key))
		} else {
			fmt.Fprintln(out, "ОШИБКА: неверный запрос")
			return
		}
	}
}
