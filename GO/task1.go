package main

import (
	"bufio"
	"fmt"
	"io"
)

func task1(in io.Reader, out io.Writer) {
	reader := bufio.NewReader(in)
	var n, m int
	if _, err := fmt.Fscan(reader, &n, &m); err != nil || n <= 0 || m < 0 {
		fmt.Fprintln(out, "ОШИБКА: ожидалось n > 0, m >= 0")
		return
	}
	var graph Array[ForwardList[int]]
	var used Array[bool]
	for i := 0; i < n; i++ {
		graph.MPush(ForwardList[int]{})
		used.MPush(false)
	}
	for i := 0; i < m; i++ {
		var a, b int
		if _, err := fmt.Fscan(reader, &a, &b); err != nil || a < 1 || a > n || b < 1 || b > n {
			fmt.Fprintln(out, "ОШИБКА: неверное ребро")
			return
		}
		graph.data[a-1].FPushFront(b - 1)
		graph.data[b-1].FPushFront(a - 1)
	}
	var start int
	if _, err := fmt.Fscan(reader, &start); err != nil || start < 1 || start > n {
		fmt.Fprintln(out, "ОШИБКА: неверная стартовая вершина")
		return
	}
	var st Stack[int]
	st.SPush(start - 1)
	for !st.SEmpty() {
		v, _ := st.SPop()
		if used.data[v] {
			continue
		}
		used.data[v] = true
		fmt.Fprintf(out, "%d ", v+1)
		for cur := graph.data[v].head; cur != nil; cur = cur.next {
			if !used.data[cur.value] {
				st.SPush(cur.value)
			}
		}
	}
	fmt.Fprintln(out)
}
