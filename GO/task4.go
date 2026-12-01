package main

import (
	"fmt"
	"io"
)

func task4(in io.Reader, out io.Writer) {
	var count Array[int]
	for i := 0; i < 256; i++ {
		count.MPush(0)
	}
	input, err := io.ReadAll(in)
	if err != nil {
		fmt.Fprintln(out, "ОШИБКА: чтение ввода")
		return
	}
	for _, c := range input {
		if c != ' ' && c != '\n' && c != '\r' {
			v, _ := count.MGet(int(c))
			count.MSetInd(int(c), v+1)
		}
	}
	mx := 0
	for _, v := range count.data {
		if v > mx {
			mx = v
		}
	}
	for row := mx; row > 0; row-- {
		for _, v := range count.data {
			if v > 0 {
				if v >= row {
					fmt.Fprint(out, "#")
				} else {
					fmt.Fprint(out, " ")
				}
			}
		}
		fmt.Fprintln(out)
	}
	for i, v := range count.data {
		if v > 0 {
			fmt.Fprintf(out, "%c", byte(i))
		}
	}
	fmt.Fprintln(out)
}
