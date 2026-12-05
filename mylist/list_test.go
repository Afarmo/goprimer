package mylist

import "testing"

func TestNew(t *testing.T) {
	list := New()

	if list == nil {
		t.Fatalf("New() returned nil")
	}

	if list.Len() != 0 {
		t.Errorf("New().Len() = %d; want 0", list.Len())
	}

	if list.root.prev != &list.root || list.root.next != &list.root {
		t.Errorf("New() did not initialize root pointers")
	}
}

func TestInit(t *testing.T) {
	var list List

	got := list.Init()

	if got != &list {
		t.Errorf("Init() did not return original list")
	}

	if list.Len() != 0 {
		t.Errorf("Init().Len() = %d; want 0", list.Len())
	}

	if list.root.prev != &list.root || list.root.next != &list.root {
		t.Errorf("Init() did not initialize root pointers")
	}

	list.PushBack(100)
	list.PushBack(200)

	list.Init()

	if list.Len() != 0 {
		t.Errorf("Init() after PushBack(): Len() = %d; want 0", list.Len())
	}

	if list.root.next != &list.root || list.root.prev != &list.root {
		t.Errorf("Init() did not restet root pointers")
	}

}

func TestFront(t *testing.T) {
	list := New()

	if list.Front() != nil {
		t.Errorf("Front() on an empty list should return nil")
	}
	first := list.PushBack(100)

	if list.Front() != first {
		t.Errorf("Front() = %v: want %v", list.Front(), first)
	}
}

func TestPushBack(t *testing.T) {
	list := New()

	first := list.PushBack(100)
	second := list.PushBack(200)
	third := list.PushBack(300)

	if list.Len() != 3 {
		t.Fatalf("Len() = %d; want 3", list.Len())
	}

	if list.Front() != first {
		t.Errorf("Front() does not return first element")
	}

	if first.next != second || second.next != third {
		t.Errorf("Next pointers are incorrect")
	}

	if third.next != &list.root {
		t.Errorf("Last element does not point to root")
	}

	if third.prev != second || second.prev != first || first.prev != &list.root {
		t.Errorf("Prev pointers are incorrect")
	}
}

func TestLen(t *testing.T) {
	list := New()

	if list.Len() != 0 {
		t.Errorf("Len() = %d; want 0", list.Len())
	}

	list.PushBack(100)

	if list.Len() != 1 {
		t.Errorf("Len() = %d; want 1", list.Len())
	}

	list.PushBack(200)

	if list.Len() != 2 {
		t.Errorf("Len() = %d; want 2", list.Len())
	}
}

func TestNext(t *testing.T) {
	list := New()

	first := list.PushBack(100)
	second := list.PushBack(200)
	third := list.PushBack(300)

	if list.root.Next() != first {
		t.Errorf("Root's Next() did not return first element")
	}

	if first.Next() != second {
		t.Errorf("First element's Next() did not return second element")
	}

	if second.Next() != third {
		t.Errorf("Second element's Next() did not return third element")
	}

	if third.Next() != &list.root {
		t.Errorf("Last element's Next() did not return root")
	}
}

func TestInsertAfter(t *testing.T) {
	list := New()

	first := list.PushBack(100)
	last := list.PushBack(300)

	// Insert between two elements
	inserted := list.InsertAfter(200, first)

	if inserted == nil {
		t.Fatalf("InsertAfter() returned nil")
	}

	if inserted.Value != 200 {
		t.Errorf("InsertAfter().Value = %d; want 200", inserted.Value)
	}

	if first.Next() != inserted || inserted.Next() != last {
		t.Errorf("InsertAfter() did not correctly update next pointers")
	}

	if inserted.prev != first || last.prev != inserted {
		t.Errorf("InsertAfter() did not correctly update prev pointers")
	}

	if list.Len() != 3 {
		t.Errorf("Len() = %d; want 3", list.Len())
	}

	// Insert after the last element.
	insertedLast := list.InsertAfter(400, last)

	if insertedLast == nil {
		t.Fatalf("InsertAfter() returned nil when inserting after last element")
	}

	if last.Next() != insertedLast || insertedLast.Next() != &list.root {
		t.Error("InsertAfter() did not correctly update next pointers")
	}

	if insertedLast.prev != last || list.root.prev != insertedLast {
		t.Error("InsertAfter() did not correctly update prev pointers")
	}

	if list.Len() != 4 {
		t.Errorf("Len() = %d; want 4", list.Len())
	}

	// Reject an element belonging to another list
	otherList := New()
	foreignElement := otherList.PushBack(500)

	if got := list.InsertAfter(600, foreignElement); got != nil {
		t.Errorf("InsertAfter() should return nil for an element belonging to another list")

	}

	if list.Len() != 4 || otherList.Len() != 1 {
		t.Error("InsertAfter() modified a list when given a foreign element")
	}

	// Reject a nil mark
	if got := list.InsertAfter(600, nil); got != nil {
		t.Errorf("InsertAfter() should return nil when a mark is nil")

	}

	if list.Len() != 4 {
		t.Errorf("Len() = %d; want 4 after invalid insertion", list.Len())
	}
}

func TestRemove(t *testing.T) {
	list := New()

	first := list.PushBack(100)
	middle := list.PushBack(200)
	last := list.PushBack(300)

	// Remove a middle element
	if got := list.Remove(middle); got != 200 {
		t.Errorf("Remove() = %v; want 200", got)
	}

	if first.Next() != last || last.prev != first {
		t.Error("Remove() did not correctly update neighboring elements")
	}

	if list.Len() != 2 {
		t.Errorf("Len() = %d; want 2", list.Len())
	}

	if middle.prev != nil || middle.next != nil || middle.list != nil {
		t.Error("Remove() did not clear the removed element's pointers")
	}

	// Remove the first element
	if got := list.Remove(first); got != 100 {
		t.Errorf("Remove() = %v; want 100", got)
	}

	if list.Front() != last || list.Len() != 1 {
		t.Error("Remove() did not correctly update the front element")
	}

	// Remove the last element
	if got := list.Remove(last); got != 300 {
		t.Errorf("Remove() = %v; want 300", got)
	}

	if list.Len() != 0 || list.Front() != nil {
		t.Error("Remove() did not correctly empty the list")
	}

	if list.root.next != &list.root || list.root.prev != &list.root {
		t.Error("Remove() did not restore the empty list's root pointers")
	}

	// Reject nil
	if got := list.Remove(nil); got != nil {
		t.Errorf("Remove(nil) = %v; want nil", got)
	}

	// Reject an element belonging to another list
	otherList := New()
	foreignElement := otherList.PushBack(400)

	if got := list.Remove(foreignElement); got != nil {
		t.Errorf("Remove() with foreign element = %v; want nil", got)
	}

	if list.Len() != 0 || otherList.Len() != 1 {
		t.Error("Remove() modified a list when given a foreign element")
	}
}
