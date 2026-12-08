package mylist

type Element struct {
	Value      any
	prev, next *Element

	list *List
}

func (e *Element) Next() *Element {
	if ele := e.next; e.list != nil && ele != &e.list.root {
		return ele
	}

	return e.next
}

type List struct {
	root Element
	len  int
}

func New() *List {
	return new(List).Init()
}

func (l *List) Init() *List {
	l.root = Element{
		prev: &l.root,
		next: &l.root,
		list: l,
	}

	l.len = 0
	return l
}

func (l *List) Len() int {
	return l.len
}

func (l *List) Front() *Element {
	if l.len == 0 {
		return nil
	}

	return l.root.next
}

func (l *List) PushBack(v any) *Element {
	newElement := &Element{
		Value: v,
		prev:  l.root.prev,
		next:  &l.root,
		list:  l,
	}
	l.root.prev.next = newElement
	l.root.prev = newElement
	l.len += 1

	return newElement
}

func (l *List) InsertAfter(v any, mark *Element) *Element {
	if mark == nil || mark.list != l {
		return nil
	}

	newElement := &Element{
		Value: v,
		prev:  mark,
		next:  mark.next,
		list:  l,
	}

	mark.next, mark.next.prev = newElement, newElement
	l.len += 1

	return newElement
}

func (l *List) Remove(e *Element) any {
	if e == nil || e.list != l {
		return nil
	}

	e.prev.next, e.next.prev = e.next, e.prev
	l.len -= 1
	e.prev = nil
	e.next = nil
	e.list = nil

	return e.Value
}
