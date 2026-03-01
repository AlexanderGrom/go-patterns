// Package prototype is an example of the Prototype Pattern.
//
// In the following example, we are implementing a cloning system.
// The Prototyper interface defines a method for cloning objects,
// allowing new objects to be created by copying existing ones.
//
// This usage example demonstrates:
//  1. Prototyper interface with Clone method
//  2. Concrete product that implements the cloning interface
//  3. Creating new objects by cloning existing ones
//
// The example is meant to show how to create new objects by copying
// existing instances, which can be more efficient than creating from scratch.
package prototype

// Prototyper defines the interface for cloning objects.
type Prototyper interface {
	Clone() Prototyper
	GetName() string
}

// ConcreteProduct implements a product that can be cloned.
type ConcreteProduct struct {
	name string
}

// NewConcreteProduct creates a new product with the given name.
func NewConcreteProduct(name string) Prototyper {
	return &ConcreteProduct{
		name: name,
	}
}

// GetName returns the product's name.
func (p *ConcreteProduct) GetName() string {
	return p.name
}

// Clone creates and returns a copy of the product.
func (p *ConcreteProduct) Clone() Prototyper {
	return &ConcreteProduct{p.name}
}
