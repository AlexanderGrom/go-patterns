// Package chain_of_responsibility is an example of the Chain Of Responsibility Pattern.
//
// In the following example, we are processing requests through a chain of handlers.
// Each handler either handles the request or passes it to the next handler in the chain.
//
// This usage example demonstrates:
//  1. Creating a chain of handlers (A -> B -> C)
//  2. Each handler processes messages with a specific value (1, 2, or 3)
//  3. Requests propagate through the chain until handled
//
// The example is meant to show how requests travel through the chain
// and how each handler decides to process or forward the request.
package chain_of_responsibility

// Handler defines the interface for processing requests in the chain.
type Handler interface {
	// SendRequest processes a message or forwards it to the next handler.
	SendRequest(message int) string
}

// HandlerA handles messages with value 1.
type HandlerA struct {
	next Handler
}

// SendRequest processes message 1 or forwards to the next handler.
func (h *HandlerA) SendRequest(message int) string {
	if message == 1 {
		return "Handler A processed message 1"
	}
	if h.next != nil {
		return h.next.SendRequest(message)
	}
	return ""
}

// HandlerB handles messages with value 2.
type HandlerB struct {
	next Handler
}

// SendRequest processes message 2 or forwards to the next handler.
func (h *HandlerB) SendRequest(message int) string {
	if message == 2 {
		return "Handler B processed message 2"
	}
	if h.next != nil {
		return h.next.SendRequest(message)
	}
	return ""
}

// HandlerC handles messages with value 3.
type HandlerC struct {
	next Handler
}

// SendRequest processes message 3 or forwards to the next handler.
func (h *HandlerC) SendRequest(message int) string {
	if message == 3 {
		return "Handler C processed message 3"
	}
	if h.next != nil {
		return h.next.SendRequest(message)
	}
	return ""
}
