// Package observer is an example of the Observer Pattern.
// Push model - publisher sends state to all observers.
//
// In the following example, we are implementing a notification system.
// Publisher maintains a list of observers and notifies them of state changes.
// Observers automatically update when publisher's state changes.
//
// This usage example demonstrates:
//  1. Publisher interface for attaching observers and sending notifications
//  2. Observer interface for receiving updates
//  3. Concrete publisher that tracks state and notifies all observers
//  4. Concrete observers that update their state when notified
//
// The example uses the push model where publisher sends the state
// directly to all observers during notification.
package observer

// Publisher defines the interface for managing observers and sending updates.
type Publisher interface {
	// Attach adds a new observer to the notification list.
	Attach(observer Observer)
	// SetState changes the publisher's internal state.
	SetState(state string)
	// Notify sends the current state to all attached observers.
	Notify()
}

// Observer defines the interface for receiving updates from publisher.
type Observer interface {
	// Update is called by publisher when state changes.
	Update(state string)
}

// ConcretePublisher implements the Publisher interface.
type ConcretePublisher struct {
	observers []Observer
	state     string
}

// NewPublisher creates and returns a new ConcretePublisher.
func NewPublisher() Publisher {
	return &ConcretePublisher{}
}

// Attach adds a new observer to the notification list.
func (p *ConcretePublisher) Attach(observer Observer) {
	p.observers = append(p.observers, observer)
}

// SetState updates the publisher's internal state.
func (p *ConcretePublisher) SetState(state string) {
	p.state = state
}

// Notify sends the current state to all attached observers.
// Push model - publisher pushes state to observers.
func (p *ConcretePublisher) Notify() {
	for _, observer := range p.observers {
		observer.Update(p.state)
	}
}

// ConcreteObserver implements the Observer interface.
type ConcreteObserver struct {
	state string
}

// Update sets the observer's state to match the publisher's state.
func (o *ConcreteObserver) Update(state string) {
	o.state = state
}
