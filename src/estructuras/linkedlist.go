package estructuras

import "fmt"

type LinkedList struct {
	head *LinkedNode
	tail *LinkedNode
	size int
}

// NewLinkedList crea una nueva lista vacía.
func NewLinkedList() *LinkedList {
	return &LinkedList{}
}

// Head devuelve el primer nodo de la lista.
func (l *LinkedList) Head() *LinkedNode {
	return l.head
}

// Tail devuelve el último nodo de la lista.
func (l *LinkedList) Tail() *LinkedNode {
	return l.tail
}

// Size devuelve el tamaño de la lista.
func (l *LinkedList) Size() int {
	return l.size
}

// IsEmpty evalúa si la lista está vacía.
func (l *LinkedList) IsEmpty() bool {
	return l.size == 0
}

// Clear elimina todos los nodos de la lista.
func (l *LinkedList) Clear() {
	l.head = nil
	l.tail = nil
	l.size = 0
}

// Prepend inserta un dato al inicio de la lista.
func (l *LinkedList) Prepend(data interface{}) {
	newNode := NewLinkedListNode(data)
	if l.IsEmpty() {
		l.tail = newNode
	} else {
		newNode.SetNext(l.head)
	}
	l.head = newNode
	l.size++
}

// Append inserta un dato al final de la lista.
func (l *LinkedList) Append(data interface{}) {
	newNode := NewLinkedListNode(data)
	if l.IsEmpty() {
		l.head = newNode
	} else {
		l.tail.SetNext(newNode)
	}
	l.tail = newNode
	l.size++
}

// Find busca un dato en la lista, si lo encuentra devuelve el nodo
// correspondiente, si no lo encuentra devuelve nil
func (l *LinkedList) Find(data interface{}) *LinkedNode {
	for current := l.head; current != nil; current = current.Next() {
		if current.Data() == data {
			return current
		}
	}

	return nil
}

// RemoveFirst elimina el primer nodo de la lista.
func (l *LinkedList) RemoveFirst() {
	if l.IsEmpty() {
		return
	}

	l.head = l.head.Next()

	if l.head == nil {
		l.tail = nil
	}

	l.size--
}

// RemoveLast elimina el último nodo de la lista.
func (l *LinkedList) RemoveLast() {
	if l.IsEmpty() {
		return
	}

	if l.Size() == 1 {
		l.head = nil
		l.tail = nil
	} else {
		current := l.head
		for current.Next() != l.tail {
			current = current.Next()
		}
		current.SetNext(nil)
		l.tail = current
	}
	l.size--
}

// Remove elimina un la primera aparición de un dato en la lista.
func (l *LinkedList) Remove(data interface{}) {
	node := l.Find(data)

	if node == nil {
		return
	}

	if node == l.head {
		l.RemoveFirst()

		return
	}

	current := l.Head()

	for current.Next() != node {
		current = current.Next()
	}

	current.SetNext(node.Next())

	if node == l.tail {
		l.tail = current
	}
	l.size--
}

// String devuelve una representación en cadena de la lista.
func (l *LinkedList) String() string {
	if l.IsEmpty() {
		return "LinkedList: []"
	}

	result := "LinkedList: "

	current := l.Head()
	for {
		result += fmt.Sprintf("[%v]", current.Data())
		if !current.HasNext() {
			break
		}
		result += " → "
		current = current.Next()
	}

	return result
}
