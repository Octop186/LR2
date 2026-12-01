package main

import (
	"bufio"
	"fmt"
	"io"
)

func task3(in io.Reader, out io.Writer) {
	reader := bufio.NewReader(in)
	var n int
	if _, err := fmt.Fscan(reader, &n); err != nil || n < 0 {
		fmt.Fprintln(out, "ОШИБКА: неверное n")
		return
	}
	positions := newStringSet(n)
	for i := 0; i < n; i++ {
		var a, b int
		if _, err := fmt.Fscan(reader, &a, &b); err != nil {
			fmt.Fprintln(out, "ОШИБКА: ожидались a b")
			return
		}
		if a >= 0 && a < n && b >= 0 && b == n-1-a {
			positions.Add(fmt.Sprintf("%d:%d", a, b))
		}
	}
	fmt.Fprintln(out, positions.size)
}
