package main

import (
	"fmt"
	"io"
)

type Stack[T comparable] struct{ head *FNode[T] }

func (s *Stack[T]) SEmpty() bool { return s.head == nil }
func (s *Stack[T]) SPush(v T)    { s.head = &FNode[T]{value: v, next: s.head} }
func (s *Stack[T]) SPop() (T, error) {
	if s.SEmpty() {
		var zero T
		return zero, fmt.Errorf("ОШИБКА: стек пуст")
	}
	v := s.head.value
	s.head = s.head.next
	return v, nil
}
func (s *Stack[T]) STop() (T, error) {
	if s.SEmpty() {
		var zero T
		return zero, fmt.Errorf("ОШИБКА: стек пуст")
	}
	return s.head.value, nil
}
func (s *Stack[T]) SPrint(w io.Writer) {
	fmt.Fprint(w, "S[")
	for cur := s.head; cur != nil; cur = cur.next {
		fmt.Fprint(w, cur.value, " ")
	}
	fmt.Fprintln(w, "]")
}
