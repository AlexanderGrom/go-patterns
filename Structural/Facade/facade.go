// Package facade is an example of the Facade Pattern.
//
// In the following example, we are implementing a simple life simulator.
// The Facade pattern provides a unified interface to a set of interfaces
// in a subsystem. Man facade defines a higher-level interface that makes
// the subsystem easier to use.
//
// This usage example demonstrates:
//  1. Complex subsystems (House, Tree, Child) with their own interfaces
//  2. Facade (Man) that provides a simple interface to the subsystems
//  3. Client code that only interacts with the facade
//
// The example is meant to show how to provide a simplified interface
// to a complex subsystem, reducing dependencies and making the system
// easier to use.
package facade

import (
	"strings"
)

// NewMan creates a new Man facade with all subsystems initialized.
func NewMan() *Man {
	return &Man{
		house: &House{},
		tree:  &Tree{},
		child: &Child{},
	}
}

// Man implements the facade that provides a simple interface to
// the complex subsystems (House, Tree, Child).
type Man struct {
	house *House
	tree  *Tree
	child *Child
}

// Todo returns a summary of everything the man needs to do in life.
// It coordinates the subsystems and combines their results.
func (m *Man) Todo() string {
	result := []string{
		m.house.Build(),
		m.tree.Grow(),
		m.child.Born(),
	}
	return strings.Join(result, "\n")
}

// House represents a subsystem for building-related operations.
type House struct {
}

// Build returns the house building action.
func (h *House) Build() string {
	return "Build house"
}

// Tree represents a subsystem for tree-related operations.
type Tree struct {
}

// Grow returns the tree growing action.
func (t *Tree) Grow() string {
	return "Tree grow"
}

// Child represents a subsystem for child-related operations.
type Child struct {
}

// Born returns the child birth action.
func (c *Child) Born() string {
	return "Child born"
}
