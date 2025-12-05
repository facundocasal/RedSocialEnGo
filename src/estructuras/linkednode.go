package estructuras

type LinkedNode struct {
	data interface{}
	next *LinkedNode
}

// NewLinkedListNode crea un nuevo nodo de lista enlazada con el dato especificado.
func NewLinkedListNode(data interface{}) *LinkedNode {
	return &LinkedNode{data: data}
}

// SetData establece el dato almacenado en el nodo.
func (n *LinkedNode) SetData(data interface{}) {
	n.data = data
}

// Data devuelve el dato almacenado en el nodo.
func (n *LinkedNode) Data() interface{} {
	return n.data
}

// SetNext establece el nodo siguiente al nodo actual.
func (n *LinkedNode) SetNext(newNext *LinkedNode) {
	n.next = newNext
}

// Next devuelve el nodo siguiente al nodo actual.
func (n *LinkedNode) Next() *LinkedNode {
	return n.next
}

// HasNext evalúa si el nodo actual tiene asignado un nodo siguiente.
func (n *LinkedNode) HasNext() bool {
	return n.next != nil
}
