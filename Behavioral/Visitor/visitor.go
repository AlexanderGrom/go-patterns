// Package visitor is an example of the Visitor Pattern.
//
// In the following example, we are implementing a city exploration system.
// A person (visitor) can visit different places (sushi bar, pizzeria, burger bar)
// and perform place-specific actions without modifying the places themselves.
//
// This usage example demonstrates:
//  1. Visitor interface with methods for each place type
//  2. Place interface that accepts visitors
//  3. Concrete visitor (People) that implements operations for all places
//  4. Concrete places with their specific behaviors
//  5. Collection (City) that can be visited as a whole
//
// The example is meant to show how to add new operations to existing
// object structures without modifying them.
package visitor

// Visitor defines operations to be performed on different types of places.
type Visitor interface {
	VisitSushiBar(p *SushiBar) string
	VisitPizzeria(p *Pizzeria) string
	VisitBurgerBar(p *BurgerBar) string
}

// Place defines an interface for elements that can be visited.
type Place interface {
	Accept(v Visitor) string
}

// People implements the Visitor interface for a person exploring places.
type People struct {
}

// VisitSushiBar implements visiting a sushi bar.
func (v *People) VisitSushiBar(p *SushiBar) string {
	return p.BuySushi()
}

// VisitPizzeria implements visiting a pizzeria.
func (v *People) VisitPizzeria(p *Pizzeria) string {
	return p.BuyPizza()
}

// VisitBurgerBar implements visiting a burger bar.
func (v *People) VisitBurgerBar(p *BurgerBar) string {
	return p.BuyBurger()
}

// City represents a collection of places that can be visited.
type City struct {
	places []Place
}

// Add appends a new place to the city.
func (c *City) Add(p Place) {
	c.places = append(c.places, p)
}

// Accept makes the visitor visit all places in the city.
func (c *City) Accept(v Visitor) string {
	var result string
	for _, p := range c.places {
		result += p.Accept(v)
	}
	return result
}

// SushiBar represents a place that sells sushi.
type SushiBar struct {
}

// Accept allows a visitor to visit the sushi bar.
func (s *SushiBar) Accept(v Visitor) string {
	return v.VisitSushiBar(s)
}

// BuySushi returns the sushi bar's specific operation.
func (s *SushiBar) BuySushi() string {
	return "Buy sushi..."
}

// Pizzeria represents a place that sells pizza.
type Pizzeria struct {
}

// Accept allows a visitor to visit the pizzeria.
func (p *Pizzeria) Accept(v Visitor) string {
	return v.VisitPizzeria(p)
}

// BuyPizza returns the pizzeria's specific operation.
func (p *Pizzeria) BuyPizza() string {
	return "Buy pizza..."
}

// BurgerBar represents a place that sells burgers.
type BurgerBar struct {
}

// Accept allows a visitor to visit the burger bar.
func (b *BurgerBar) Accept(v Visitor) string {
	return v.VisitBurgerBar(b)
}

// BuyBurger returns the burger bar's specific operation.
func (b *BurgerBar) BuyBurger() string {
	return "Buy burger..."
}
