package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func task2(args []string, in io.Reader, out io.Writer) {
	var file, query string
	for i := 0; i < len(args); i++ {
		if args[i] == "--file" && i+1 < len(args) {
			i++
			file = args[i]
		} else if args[i] == "--query" && i+1 < len(args) {
			i++
			query = args[i]
		} else {
			fmt.Fprintln(out, "ОШИБКА: неверный аргумент")
			return
		}
	}
	set := newStringSet(101)
	execute := func(line string, loading bool) {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			if len(fields) > 0 {
				fmt.Fprintln(out, "ОШИБКА: ожидается команда и элемент")
			}
			return
		}
		op, value := fields[0], fields[1]
		switch op {
		case "SETADD":
			set.Add(value)
		case "SETDEL":
			set.Del(value)
		case "SET_AT":
			if !loading {
				if set.Contains(value) {
					fmt.Fprintln(out, "TRUE")
				} else {
					fmt.Fprintln(out, "FALSE")
				}
			}
			return
		default:
			fmt.Fprintln(out, "ОШИБКА: неизвестная команда")
			return
		}
		if !loading && file != "" {
			f, err := os.OpenFile(file, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
			if err != nil {
				fmt.Fprintln(out, "ОШИБКА: запись файла")
				return
			}
			_, err = fmt.Fprintln(f, op, value)
			closeErr := f.Close()
			if err != nil || closeErr != nil {
				fmt.Fprintln(out, "ОШИБКА: запись файла")
			}
		}
	}
	if file != "" {
		f, err := os.Open(file)
		if err != nil && !os.IsNotExist(err) {
			fmt.Fprintln(out, "ОШИБКА: чтение файла")
			return
		}
		if err == nil {
			scan := bufio.NewScanner(f)
			for scan.Scan() {
				execute(scan.Text(), true)
			}
			f.Close()
			if scan.Err() != nil {
				fmt.Fprintln(out, "ОШИБКА: чтение файла")
				return
			}
		}
	}
	if query != "" {
		execute(query, false)
	} else {
		scan := bufio.NewScanner(in)
		for scan.Scan() {
			execute(scan.Text(), false)
		}
		if scan.Err() != nil {
			fmt.Fprintln(out, "ОШИБКА: чтение ввода")
		}
	}
}
