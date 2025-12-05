package estructuras

import "errors"

// Queue representa una cola genérica utilizando una lista enlazada.

type Queue struct {
	list *LinkedList
}

func NewQueue() *Queue {
	return &Queue{list: NewLinkedList()}
}

func (q *Queue) Enqueue(dato any) {
	q.list.Append(dato)
}

func (q *Queue) Dequeue() (T any, err error) {
	var x any
	if q.list.IsEmpty() {
		return x, errors.New("cola vacía")
	}
	x = q.list.Head().Data()
	q.list.RemoveFirst()
	return x, nil
}

func (q *Queue) Front() (T any, err error) {
	var x interface{}
	if q.list.IsEmpty() {
		return x, errors.New("cola vacía")
	}
	x = q.list.Head().Data()
	return x, nil
}

func (q *Queue) IsEmpty() bool {
	return q.list.IsEmpty()
}

func (q *Queue) Size() int{
	return q.list.Size()
}
