// Package iterator is an example of the Iterator Pattern.
//
// In the following example, we are implementing a book shelf that can be
// traversed with an iterator. The iterator provides a way to access elements
// of a collection sequentially without exposing the underlying structure.
//
// This usage example demonstrates:
//  1. Iterator interface with navigation methods (Next, Prev, Reset, End)
//  2. Aggregate interface for creating iterators
//  3. Concrete collection (BookShelf) that stores books
//  4. Concrete iterator (BookIterator) that traverses the collection
//
// The example is meant to show how clients can iterate over a collection
// without knowing its internal representation.
package iterator

// Iterator provides an interface for traversing a collection.
type Iterator interface {
	Index() int
	Value() interface{}
	Has() bool
	Next()
	Prev()
	Reset()
	End()
}

// Aggregate provides an interface for creating an iterator.
type Aggregate interface {
	Iterator() Iterator
}

// BookIterator implements the Iterator interface for BookShelf.
type BookIterator struct {
	shelf    *BookShelf
	index    int // current position for external access
	internal int // internal position for navigation
}

// Index returns the current position in the collection.
func (i *BookIterator) Index() int {
	return i.index
}

// Value returns the current book at the iterator position.
func (i *BookIterator) Value() interface{} {
	if i.index < 0 || i.index >= len(i.shelf.Books) {
		return nil
	}
	return i.shelf.Books[i.index]
}

// Has checks if the current internal position is valid.
func (i *BookIterator) Has() bool {
	return i.internal >= 0 && i.internal < len(i.shelf.Books)
}

// Next moves the iterator forward by one position.
func (i *BookIterator) Next() {
	i.internal++
	if i.Has() {
		i.index++
	}
}

// Prev moves the iterator backward by one position.
func (i *BookIterator) Prev() {
	i.internal--
	if i.Has() {
		i.index--
	}
}

// Reset positions the iterator at the beginning.
func (i *BookIterator) Reset() {
	i.index = 0
	i.internal = 0
}

// End positions the iterator at the last element.
func (i *BookIterator) End() {
	i.index = len(i.shelf.Books) - 1
	i.internal = i.index
}

// BookShelf implements the Aggregate interface and stores books.
type BookShelf struct {
	Books []*Book
}

// Iterator creates a new iterator for the book shelf.
func (b *BookShelf) Iterator() Iterator {
	return &BookIterator{shelf: b}
}

// Add appends a book to the collection.
func (b *BookShelf) Add(book *Book) {
	b.Books = append(b.Books, book)
}

// Book represents a single book in the collection.
type Book struct {
	Name string
}
