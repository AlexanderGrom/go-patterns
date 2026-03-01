// Package bridge is an example of the Bridge Pattern.
//
// In the following example, we are implementing a car and engine system.
// The Bridge pattern decouples an abstraction (Car) from its implementation (Engine)
// so they can vary independently. Different cars can use different engines
// without modifying either hierarchy.
//
// This usage example demonstrates:
//  1. Abstraction (Car) that depends on implementation interface
//  2. Implementation interface (Enginer) that defines engine behavior
//  3. Concrete implementations (Suzuki, Honda, Lada engines)
//  4. Client can combine any car with any engine
//
// The example is meant to show how to separate abstraction from implementation
// and allow them to evolve independently.
package bridge

// Carer defines the abstraction interface for cars.
type Carer interface {
	Rase() string
}

// Enginer defines the implementation interface for engines.
type Enginer interface {
	GetSound() string
}

// Car implements the abstraction and maintains a reference to an engine.
type Car struct {
	engine Enginer
}

// NewCar creates a new car with the specified engine.
func NewCar(engine Enginer) Carer {
	return &Car{
		engine: engine,
	}
}

// Rase returns the sound of the car's engine when started.
func (c *Car) Rase() string {
	return c.engine.GetSound()
}

// EngineSuzuki implements a Suzuki engine.
type EngineSuzuki struct {
}

// GetSound returns the distinctive sound of a Suzuki engine.
func (e *EngineSuzuki) GetSound() string {
	return "SssuuuuZzzuuuuKkiiiii"
}

// EngineHonda implements a Honda engine.
type EngineHonda struct {
}

// GetSound returns the distinctive sound of a Honda engine.
func (e *EngineHonda) GetSound() string {
	return "HhoooNnnnnnnnnDddaaaaaaa"
}

// EngineLada implements a Lada engine.
type EngineLada struct {
}

// GetSound returns the distinctive sound of a Lada engine.
func (e *EngineLada) GetSound() string {
	return "PhhhhPhhhhPhPhPhPhPh"
}
