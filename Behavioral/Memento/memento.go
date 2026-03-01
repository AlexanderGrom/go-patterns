// Package memento is an example of the Memento Pattern.
//
// In the following example, we are implementing an undo mechanism.
// Originator creates and restores its state, Memento stores snapshots,
// and Caretaker manages the saved states without examining them.
//
// This usage example demonstrates:
//  1. Originator that can save and restore its state
//  2. Memento that stores state snapshots (immutable)
//  3. Caretaker that holds mementos without accessing their contents
//
// The example is meant to show how state can be captured and restored
// without breaking encapsulation.
package memento

// Originator represents an object whose state needs to be saved and restored.
type Originator struct {
	State string
}

// CreateMemento saves the current state into a memento.
func (o *Originator) CreateMemento() *Memento {
	return &Memento{state: o.State}
}

// SetMemento restores a previously saved state from a memento.
func (o *Originator) SetMemento(memento *Memento) {
	o.State = memento.GetState()
}

// Memento stores a snapshot of the Originator's state.
// It provides restricted access - only Originator can read the state.
type Memento struct {
	state string
}

// GetState returns the stored state (intended for Originator use only).
func (m *Memento) GetState() string {
	return m.state
}

// Caretaker manages mementos without modifying or inspecting them.
// It's responsible for safekeeping and returning mementos to Originator.
type Caretaker struct {
	Memento *Memento
}
