// Package factory_method is an example of the Factory Method pattern.
//
// In the following example, we are implementing a product creation system.
// The Creator defines a factory method that creates products based on an action.
// Concrete products implement a common interface, allowing them to be used
// interchangeably.
//
// This usage example demonstrates:
//  1. Creator interface with factory method for creating products
//  2. Product interface that all products must implement
//  3. ConcreteCreator that implements the factory method
//  4. Concrete products (A, B, C) with specific implementations
//
// The example is meant to show how to delegate object creation to subclasses
// and provide a way to create objects without specifying exact classes.
package factory_method

import (
	"log"
)

// action represents the type of product to create.
type action string

const (
	A action = "A"
	B action = "B"
	C action = "C"
)

// Creator defines the factory method interface.
type Creator interface {
	CreateProduct(action action) Product // Factory Method
}

// Product defines the interface for all products created by the factory.
type Product interface {
	Use() string // Every product must be usable
}

// ConcreteCreator implements the Creator interface.
type ConcreteCreator struct{}

// NewCreator creates a new ConcreteCreator.
func NewCreator() Creator {
	return &ConcreteCreator{}
}

// CreateProduct is the factory method that creates products based on action.
// It returns a product matching the requested action or logs fatal error.
func (c *ConcreteCreator) CreateProduct(action action) Product {
	var product Product

	switch action {
	case A:
		product = &ConcreteProductA{string(action)}
	case B:
		product = &ConcreteProductB{string(action)}
	case C:
		product = &ConcreteProductC{string(action)}
	default:
		log.Fatalln("Unknown Action")
	}

	return product
}

// ConcreteProductA implements Product for action A.
type ConcreteProductA struct {
	action string
}

// Use returns the product's action identifier.
func (p *ConcreteProductA) Use() string {
	return p.action
}

// ConcreteProductB implements Product for action B.
type ConcreteProductB struct {
	action string
}

// Use returns the product's action identifier.
func (p *ConcreteProductB) Use() string {
	return p.action
}

// ConcreteProductC implements Product for action C.
type ConcreteProductC struct {
	action string
}

// Use returns the product's action identifier.
func (p *ConcreteProductC) Use() string {
	return p.action
}
