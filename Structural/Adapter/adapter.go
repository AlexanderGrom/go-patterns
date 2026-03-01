// Package adapter is an example of the Adapter Pattern.
//
// In the following example, we are adapting an existing Adaptee to work with
// a Target interface that our system expects. The Adapter translates calls
// from Target interface methods to Adaptee methods.
//
// This usage example demonstrates:
//  1. Target interface that the client expects to work with
//  2. Adaptee that has a different interface
//  3. Adapter that bridges between Target and Adaptee
//
// The example is meant to show how to make incompatible interfaces work together
// without modifying existing code.
package adapter

// Target defines the interface that the client uses.
type Target interface {
	Request() string
}

// Adaptee represents the existing system with an incompatible interface.
type Adaptee struct {
}

// NewAdapter creates a new adapter that wraps the adaptee.
func NewAdapter(adaptee *Adaptee) Target {
	return &Adapter{adaptee}
}

// SpecificRequest is the adaptee's existing method.
func (a *Adaptee) SpecificRequest() string {
	return "Request"
}

// Adapter adapts the Adaptee to the Target interface.
type Adapter struct {
	*Adaptee
}

// Request implements the Target interface by calling the adaptee's method.
func (a *Adapter) Request() string {
	return a.SpecificRequest()
}
