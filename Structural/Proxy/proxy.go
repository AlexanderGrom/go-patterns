// Package proxy is an example of the Proxy Pattern.
//
// In the following example, we are implementing a message proxy.
// The Proxy pattern provides a surrogate or placeholder for another object
// to control access to it. The proxy forwards requests to the real subject
// and can add additional behavior before or after forwarding.
//
// This usage example demonstrates:
//  1. Subject interface common to both RealSubject and Proxy
//  2. RealSubject that performs the actual work
//  3. Proxy that controls access and can add behavior
//  4. Lazy initialization of the real subject
//
// The example is meant to show how to use a proxy for lazy loading,
// access control, logging, or adding extra functionality without
// modifying the real subject.
package proxy

// Subject defines the common interface for RealSubject and Proxy.
type Subject interface {
	Send() string
}

// Proxy implements a surrogate that controls access to the RealSubject.
// It can add additional behavior before or after forwarding requests.
type Proxy struct {
	realSubject Subject
}

// Send forwards the request to the RealSubject, creating it if necessary,
// and decorates the result with HTML strong tags.
func (p *Proxy) Send() string {
	// Lazy initialization
	if p.realSubject == nil {
		p.realSubject = &RealSubject{}
	}
	// Additional behavior (decoration) before/after forwarding
	return "<strong>" + p.realSubject.Send() + "</strong>"
}

// RealSubject implements the actual business logic.
type RealSubject struct {
}

// Send returns the real message from the subject.
func (s *RealSubject) Send() string {
	return "I'll be back!"
}
