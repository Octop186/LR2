package main

import (
	"fmt"
	"io"
)

type Array[T any] struct{ data []T }

func (a *Array[T]) MPush(v T) { a.data = append(a.data, v) }
func (a *Array[T]) MPushIdx(idx int, v T) error {
	if idx < 0 || idx > len(a.data) {
		return fmt.Errorf("ОШИБКА: индекс %d не существует", idx)
	}
	var zero T
	a.data = append(a.data, zero)
	copy(a.data[idx+1:], a.data[idx:len(a.data)-1])
	a.data[idx] = v
	return nil
}
func (a *Array[T]) MGet(idx int) (T, error) {
	if idx < 0 || idx >= len(a.data) {
		var zero T
		return zero, fmt.Errorf("ОШИБКА: индекс %d не существует", idx)
	}
	return a.data[idx], nil
}
func (a *Array[T]) MDelInd(idx int) error {
	if idx < 0 || idx >= len(a.data) {
		return fmt.Errorf("ОШИБКА: индекс %d не существует", idx)
	}
	copy(a.data[idx:], a.data[idx+1:])
	var zero T
	a.data[len(a.data)-1] = zero
	a.data = a.data[:len(a.data)-1]
	return nil
}
func (a *Array[T]) MSetInd(idx int, v T) error {
	if idx < 0 || idx >= len(a.data) {
		return fmt.Errorf("ОШИБКА: индекс %d не существует", idx)
	}
	a.data[idx] = v
	return nil
}
func (a *Array[T]) MLen() int { return len(a.data) }
func (a *Array[T]) MPrint(w io.Writer) {
	fmt.Fprint(w, "M[")
	for _, v := range a.data {
		fmt.Fprint(w, v, " ")
	}
	fmt.Fprintln(w, "]")
}
