package estructuras

import (
	"errors"
)

// Implementar una pila ([`stack/stack.go`](stack/stack.go)) utilizando una lista.
type Stack struct {
	list *LinkedList
}

func NewStack() *Stack {
	return &Stack{list: NewLinkedList()}
}

func (s *Stack) Push(dato any) {
	s.list.Append(dato)
}

func (s *Stack) Pop() (any, error) {
	var x any
	if s.list.IsEmpty() {
		return x, errors.New("pila vacía")
	}
	x = s.list.Tail().Data()
	s.list.RemoveLast()
	return x, nil
}

func (s *Stack) Top() (any, error) {
	var x any
	if s.list.IsEmpty() {
		return x, errors.New("pila vacía")
	}
	x = s.list.Tail().Data()
	return x, nil
}

func (s *Stack) IsEmpty() bool {
	return s.list.IsEmpty()
}
