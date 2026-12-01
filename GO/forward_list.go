package main

import (
	"fmt"
	"io"
)

type FNode[T comparable] struct {
	value T
	next  *FNode[T]
}
type ForwardList[T comparable] struct{ head *FNode[T] }

func (f *ForwardList[T]) FPushFront(v T) { f.head = &FNode[T]{value: v, next: f.head} }
func (f *ForwardList[T]) FPushBack(v T) {
	n := &FNode[T]{value: v}
	if f.head == nil {
		f.head = n
		return
	}
	cur := f.head
	for cur.next != nil {
		cur = cur.next
	}
	cur.next = n
}
func (f *ForwardList[T]) findNode(v T) *FNode[T] {
	for cur := f.head; cur != nil; cur = cur.next {
		if cur.value == v {
			return cur
		}
	}
	return nil
}
func (f *ForwardList[T]) FPushAfter(ref, v T) error {
	cur := f.findNode(ref)
	if cur == nil {
		return fmt.Errorf("ОШИБКА: узла %v нет в списке", ref)
	}
	cur.next = &FNode[T]{value: v, next: cur.next}
	return nil
}
func (f *ForwardList[T]) FPushBefore(ref, v T) error {
	if f.head == nil {
		return fmt.Errorf("ОШИБКА: узла %v нет в списке", ref)
	}
	if f.head.value == ref {
		f.FPushFront(v)
		return nil
	}
	for cur := f.head; cur.next != nil; cur = cur.next {
		if cur.next.value == ref {
			cur.next = &FNode[T]{value: v, next: cur.next}
			return nil
		}
	}
	return fmt.Errorf("ОШИБКА: узла %v нет в списке", ref)
}
func (f *ForwardList[T]) FDelFront() error {
	if f.head == nil {
		return fmt.Errorf("ОШИБКА: список пуст")
	}
	f.head = f.head.next
	return nil
}
func (f *ForwardList[T]) FDelBack() error {
	if f.head == nil {
		return fmt.Errorf("ОШИБКА: список пуст")
	}
	if f.head.next == nil {
		f.head = nil
		return nil
	}
	cur := f.head
	for cur.next.next != nil {
		cur = cur.next
	}
	cur.next = nil
	return nil
}
func (f *ForwardList[T]) FDelAfter(ref T) error {
	cur := f.findNode(ref)
	if cur == nil || cur.next == nil {
		return fmt.Errorf("ОШИБКА: нет элемента после %v", ref)
	}
	cur.next = cur.next.next
	return nil
}
func (f *ForwardList[T]) FDelBefore(ref T) error {
	if f.head == nil || f.head.value == ref {
		return fmt.Errorf("ОШИБКА: нет элемента перед %v", ref)
	}
	if f.head.next != nil && f.head.next.value == ref {
		f.head = f.head.next
		return nil
	}
	for cur := f.head; cur.next != nil && cur.next.next != nil; cur = cur.next {
		if cur.next.next.value == ref {
			cur.next = cur.next.next
			return nil
		}
	}
	return fmt.Errorf("ОШИБКА: узла %v нет в списке", ref)
}
func (f *ForwardList[T]) FDelValue(v T) error {
	if f.head == nil {
		return fmt.Errorf("ОШИБКА: значения %v нет в списке", v)
	}
	if f.head.value == v {
		f.head = f.head.next
		return nil
	}
	for cur := f.head; cur.next != nil; cur = cur.next {
		if cur.next.value == v {
			cur.next = cur.next.next
			return nil
		}
	}
	return fmt.Errorf("ОШИБКА: значения %v нет в списке", v)
}
func (f *ForwardList[T]) FFind(v T) int {
	idx := 0
	for cur := f.head; cur != nil; cur, idx = cur.next, idx+1 {
		if cur.value == v {
			return idx
		}
	}
	return -1
}
func (f *ForwardList[T]) FPrint(w io.Writer) {
	fmt.Fprint(w, "F[")
	for cur := f.head; cur != nil; cur = cur.next {
		fmt.Fprint(w, cur.value, " ")
	}
	fmt.Fprintln(w, "]")
}
func (f *ForwardList[T]) FPrintRec(w io.Writer) {
	var printRec func(*FNode[T])
	printRec = func(n *FNode[T]) {
		if n == nil {
			return
		}
		fmt.Fprint(w, n.value, " ")
		printRec(n.next)
	}
	fmt.Fprint(w, "F[")
	printRec(f.head)
	fmt.Fprintln(w, "]")
}
