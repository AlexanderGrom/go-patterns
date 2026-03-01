// Package decorator is an example of the Decorator Pattern.
//
// In the following example, we are implementing a text decoration system.
// The Decorator pattern allows behavior to be added to an individual object
// dynamically without affecting the behavior of other objects from the same class.
//
// This usage example demonstrates:
//  1. Component interface that defines the base behavior
//  2. ConcreteComponent that provides the core functionality
//  3. Decorator that wraps a component and adds new behavior
//
// The example is meant to show how to attach additional responsibilities
// to an object dynamically. Decorators provide a flexible alternative to
// subclassing for extending functionality.
package decorator

// Component defines the interface for objects that can have responsibilities
// added to them dynamically.
type Component interface {
	Operation() string
}

// ConcreteComponent implements the core Component interface.
type ConcreteComponent struct {
}

// Operation returns the base string without any decoration.
func (c *ConcreteComponent) Operation() string {
	return "I am component!"
}

// ConcreteDecorator wraps a Component and adds additional behavior.
type ConcreteDecorator struct {
	component Component
}

// Operation decorates the component's result with HTML strong tags.
func (d *ConcreteDecorator) Operation() string {
	return "<strong>" + d.component.Operation() + "</strong>"
}
