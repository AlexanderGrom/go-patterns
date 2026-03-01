// Package mediator is an example of the Mediator Pattern.
//
// In the following example, we are implementing a production chain:
// Farmer grows tomatoes, Cannery makes ketchup, Shop sells it.
// The mediator coordinates communication between all colleagues,
// reducing direct dependencies between them.
//
// This usage example demonstrates:
//  1. Mediator interface for communication between colleagues
//  2. Concrete mediator that coordinates Farmer, Cannery, and Shop
//  3. Colleagues that communicate only through the mediator
//  4. Money transfers and product transformations along the chain
//
// The example is meant to show how the mediator centralizes complex
// communication logic and keeps colleagues loosely coupled.
package mediator

// Mediator defines the interface for communication between colleagues.
type Mediator interface {
	Notify(msg string)
}

// ConcreteMediator implements the mediator and coordinates all colleagues.
type ConcreteMediator struct {
	*Farmer
	*Cannery
	*Shop
}

// Notify handles messages from colleagues and coordinates the workflow.
func (m *ConcreteMediator) Notify(msg string) {
	switch msg {
	case "Farmer: Tomato complete...":
		// Farmer gets paid, Cannery starts production
		m.Cannery.AddMoney(-15000.00)
		m.Farmer.AddMoney(15000.00)
		m.Cannery.MakeKetchup(m.Farmer.GetTomato())
	case "Cannery: Ketchup complete...":
		// Cannery gets paid, Shop starts selling
		m.Shop.AddMoney(-30000.00)
		m.Cannery.AddMoney(30000.00)
		m.Shop.SellKetchup(m.Cannery.GetKetchup())
	}
}

// ConnectColleagues creates a mediator and connects all colleagues together.
func ConnectColleagues(farmer *Farmer, cannery *Cannery, shop *Shop) {
	mediator := &ConcreteMediator{
		Farmer:  farmer,
		Cannery: cannery,
		Shop:    shop,
	}

	farmer.SetMediator(mediator)
	cannery.SetMediator(mediator)
	shop.SetMediator(mediator)
}

// Farmer represents a colleague that grows tomatoes.
type Farmer struct {
	mediator Mediator
	tomato   int
	money    float64
}

// SetMediator assigns a mediator to the farmer.
func (f *Farmer) SetMediator(mediator Mediator) {
	f.mediator = mediator
}

// AddMoney changes the farmer's balance.
func (f *Farmer) AddMoney(m float64) {
	f.money += m
}

// GrowTomato starts the production chain by growing tomatoes.
func (f *Farmer) GrowTomato(tomato int) {
	f.tomato = tomato
	f.money -= 7500.00
	f.mediator.Notify("Farmer: Tomato complete...")
}

// GetTomato returns the amount of grown tomatoes.
func (f *Farmer) GetTomato() int {
	return f.tomato
}

// Cannery represents a colleague that processes tomatoes into ketchup.
type Cannery struct {
	mediator Mediator
	ketchup  int
	money    float64
}

// SetMediator assigns a mediator to the cannery.
func (c *Cannery) SetMediator(mediator Mediator) {
	c.mediator = mediator
}

// AddMoney changes the cannery's balance.
func (c *Cannery) AddMoney(m float64) {
	c.money += m
}

// MakeKetchup processes tomatoes into ketchup.
func (c *Cannery) MakeKetchup(tomato int) {
	c.ketchup = tomato
	c.mediator.Notify("Cannery: Ketchup complete...")
}

// GetKetchup returns the amount of produced ketchup.
func (c *Cannery) GetKetchup() int {
	return c.ketchup
}

// Shop represents a colleague that sells ketchup to customers.
type Shop struct {
	mediator Mediator
	money    float64
}

// SetMediator assigns a mediator to the shop.
func (s *Shop) SetMediator(mediator Mediator) {
	s.mediator = mediator
}

// AddMoney changes the shop's balance.
func (s *Shop) AddMoney(m float64) {
	s.money += m
}

// SellKetchup converts ketchup inventory into money.
func (s *Shop) SellKetchup(ketchup int) {
	s.money = float64(ketchup) * 54.75
}

// GetMoney returns the shop's current balance.
func (s *Shop) GetMoney() float64 {
	return s.money
}
