package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

func insertBST(root **CBNode, value int) {
	cur := root
	for *cur != nil {
		if value == (*cur).value {
			return
		}
		if value < (*cur).value {
			cur = &(*cur).left
		} else {
			cur = &(*cur).right
		}
	}
	*cur = &CBNode{value: value}
}
func task5(in io.Reader, out io.Writer) {
	reader := bufio.NewReader(in)
	var root *CBNode
	for {
		var token string
		if _, err := fmt.Fscan(reader, &token); err != nil {
			break
		}
		v, err := strconv.Atoi(token)
		if err != nil {
			fmt.Fprintln(out, "ОШИБКА: ожидалось целое число")
			return
		}
		if v == 0 {
			break
		}
		insertBST(&root, v)
	}
	var st Stack[*CBNode]
	cur := root
	for cur != nil || !st.SEmpty() {
		for cur != nil {
			st.SPush(cur)
			cur = cur.left
		}
		cur, _ = st.SPop()
		if cur.left == nil && cur.right == nil {
			fmt.Fprintf(out, "%d ", cur.value)
		}
		cur = cur.right
	}
	fmt.Fprintln(out)
}
