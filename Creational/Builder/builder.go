// Package builder is an example of the Builder Pattern.
//
// In the following example, we are implementing a document builder.
// The Director defines the construction steps, while the ConcreteBuilder
// implements how to build each part. This separates the construction
// process from the representation.
//
// This usage example demonstrates:
//  1. Builder interface defining steps to build a product
//  2. Director that controls the construction process
//  3. ConcreteBuilder that implements the building steps
//  4. Product that is the final result of construction
//
// The example is meant to show how to construct complex objects step by step
// and create different representations using the same construction process.
package builder

// Builder defines the interface for creating parts of a product.
type Builder interface {
	MakeHeader(str string)
	MakeBody(str string)
	MakeFooter(str string)
}

// Director orchestrates the construction process.
// It defines the order in which building steps are executed.
type Director struct {
	builder Builder
}

// Construct executes the building steps in a specific order.
func (d *Director) Construct() {
	d.builder.MakeHeader("Header")
	d.builder.MakeBody("Body")
	d.builder.MakeFooter("Footer")
}

// ConcreteBuilder implements the Builder interface to construct
// and assemble parts of the product.
type ConcreteBuilder struct {
	product *Product
}

// MakeHeader adds a header section to the document.
func (b *ConcreteBuilder) MakeHeader(str string) {
	b.product.Content += "<header>" + str + "</header>"
}

// MakeBody adds a body section to the document.
func (b *ConcreteBuilder) MakeBody(str string) {
	b.product.Content += "<article>" + str + "</article>"
}

// MakeFooter adds a footer section to the document.
func (b *ConcreteBuilder) MakeFooter(str string) {
	b.product.Content += "<footer>" + str + "</footer>"
}

// Product represents the complex object being built.
type Product struct {
	Content string
}

// Show returns the final product content.
func (p *Product) Show() string {
	return p.Content
}
