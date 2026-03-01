// Package specification provides an implementation of the Specification pattern
// for business rules validation.
//
// In the following example, we are retrieving invoices and sending them to a
// collection agency if:
//  1. they are overdue,
//  2. notices have been sent, and
//  3. they are not already with the collection agency.
//
// This example is meant to show the end result of how the logic is 'chained' together.
// The Specification pattern allows you to encapsulate business rules in a
// reusable and combinable way. Rules can be chained using AND, OR, and NOT
// operations to create complex validation logic.
//
// This usage example demonstrates:
//  1. Specification interface with logical combinators (And, Or, Not)
//  2. BaseSpecification providing default combinator implementations
//  3. Composite specifications (And, Or, Not) for combining rules
//  4. Concrete specifications (OverDue, NoticeSent, InCollection)
//  5. Method chaining for readable business rules
//
// The example is meant to show how to build complex business rules from
// simple, reusable components.
package specification

// Invoice represents a customer invoice with data needed for business rules.
type Invoice struct {
	Day    int  // Days overdue
	Notice int  // Number of notices sent
	IsSent bool // Whether already sent to collection
}

// Specification defines the interface for business rules that can be
// evaluated against an Invoice and combined with other specifications.
type Specification interface {
	IsSatisfiedBy(Invoice) bool
	And(Specification) Specification
	Or(Specification) Specification
	Not() Specification
	Relate(Specification)
}

// BaseSpecification provides default implementations for logical combinators.
// It should be embedded in all concrete specifications.
type BaseSpecification struct {
	Specification
}

// IsSatisfiedBy provides a default implementation that returns false.
// Concrete specifications should override this method.
func (b *BaseSpecification) IsSatisfiedBy(elm Invoice) bool {
	return false
}

// And creates a new specification that requires both conditions to be true.
func (b *BaseSpecification) And(spec Specification) Specification {
	and := &AndSpecification{
		Specification: b.Specification,
		compare:       spec,
	}
	and.Relate(and)
	return and
}

// Or creates a new specification that requires at least one condition to be true.
func (b *BaseSpecification) Or(spec Specification) Specification {
	or := &OrSpecification{
		Specification: b.Specification,
		compare:       spec,
	}
	or.Relate(or)
	return or
}

// Not creates a new specification that requires the condition to be false.
func (b *BaseSpecification) Not() Specification {
	not := &NotSpecification{
		Specification: b.Specification,
	}
	not.Relate(not)
	return not
}

// Relate sets the embedded specification reference.
// This internal method helps composite specifications delegate correctly.
func (b *BaseSpecification) Relate(spec Specification) {
	b.Specification = spec
}

// AndSpecification combines two specifications with logical AND.
type AndSpecification struct {
	Specification
	compare Specification
}

// IsSatisfiedBy returns true only if both specifications are satisfied.
func (a *AndSpecification) IsSatisfiedBy(elm Invoice) bool {
	return a.Specification.IsSatisfiedBy(elm) && a.compare.IsSatisfiedBy(elm)
}

// OrSpecification combines two specifications with logical OR.
type OrSpecification struct {
	Specification
	compare Specification
}

// IsSatisfiedBy returns true if either specification is satisfied.
func (o *OrSpecification) IsSatisfiedBy(elm Invoice) bool {
	return o.Specification.IsSatisfiedBy(elm) || o.compare.IsSatisfiedBy(elm)
}

// NotSpecification inverts a specification with logical NOT.
type NotSpecification struct {
	Specification
}

// IsSatisfiedBy returns true if the wrapped specification is not satisfied.
func (n *NotSpecification) IsSatisfiedBy(elm Invoice) bool {
	return !n.Specification.IsSatisfiedBy(elm)
}

// OverDueSpecification is satisfied when an invoice is 30+ days overdue.
type OverDueSpecification struct {
	Specification
}

// IsSatisfiedBy returns true if the invoice is 30 days or more overdue.
func (o *OverDueSpecification) IsSatisfiedBy(elm Invoice) bool {
	return elm.Day >= 30
}

// NewOverDueSpecification creates a new specification for overdue invoices.
func NewOverDueSpecification() Specification {
	spec := &OverDueSpecification{&BaseSpecification{}}
	spec.Relate(spec)
	return spec
}

// NoticeSentSpecification is satisfied when 3+ notices have been sent.
type NoticeSentSpecification struct {
	Specification
}

// IsSatisfiedBy returns true if the invoice has 3 or more notices sent.
func (n *NoticeSentSpecification) IsSatisfiedBy(elm Invoice) bool {
	return elm.Notice >= 3
}

// NewNoticeSentSpecification creates a new specification for notice count.
func NewNoticeSentSpecification() Specification {
	spec := &NoticeSentSpecification{&BaseSpecification{}}
	spec.Relate(spec)
	return spec
}

// InCollectionSpecification is satisfied when invoice is NOT yet in collection.
type InCollectionSpecification struct {
	Specification
}

// IsSatisfiedBy returns true if the invoice has NOT been sent to collection.
func (i *InCollectionSpecification) IsSatisfiedBy(elm Invoice) bool {
	return !elm.IsSent
}

// NewInCollectionSpecification creates a new specification for collection status.
func NewInCollectionSpecification() Specification {
	spec := &InCollectionSpecification{&BaseSpecification{}}
	spec.Relate(spec)
	return spec
}
