// Package abstract_factory is an example of the Abstract Factory Pattern.
//
// In the following example, we are implementing a drink production system.
// CocaColaFactory creates a family of related products: CocaColaWater and
// CocaColaBottle. The factory ensures that products from the same family
// work together correctly.
//
// This usage example demonstrates:
//  1. Abstract factory interface for creating product families
//  2. Abstract product interfaces (Water, Bottle) that products must implement
//  3. Concrete factory (CocaColaFactory) that creates specific products
//  4. Concrete products (CocaColaWater, CocaColaBottle) that work together
//  5. Interaction between products (bottle receives water)
//
// The example is meant to show how to create families of related objects
// without specifying their concrete classes.
package abstract_factory

// AbstractFactory defines an interface for creating families of related products.
type AbstractFactory interface {
	CreateWater(volume float64) AbstractWater
	CreateBottle(volume float64) AbstractBottle
}

// AbstractWater defines the interface for water/drink products.
type AbstractWater interface {
	GetVolume() float64
}

// AbstractBottle defines the interface for bottle products.
type AbstractBottle interface {
	PourWater(water AbstractWater) // Bottle interacts with water
	GetBottleVolume() float64
	GetWaterVolume() float64
}

// CocaColaFactory implements AbstractFactory for Coca-Cola products.
type CocaColaFactory struct {
}

// NewCocaColaFactory creates a new Coca-Cola factory.
func NewCocaColaFactory() AbstractFactory {
	return &CocaColaFactory{}
}

// CreateWater creates a Coca-Cola water product.
func (f *CocaColaFactory) CreateWater(volume float64) AbstractWater {
	return &CocaColaWater{volume: volume}
}

// CreateBottle creates a Coca-Cola bottle product.
func (f *CocaColaFactory) CreateBottle(volume float64) AbstractBottle {
	return &CocaColaBottle{volume: volume}
}

// CocaColaWater implements AbstractWater for Coca-Cola.
type CocaColaWater struct {
	volume float64
}

// GetVolume returns the volume of water in the container.
func (w *CocaColaWater) GetVolume() float64 {
	return w.volume
}

// CocaColaBottle implements AbstractBottle for Coca-Cola.
type CocaColaBottle struct {
	water  AbstractWater // Current water in the bottle
	volume float64       // Maximum bottle capacity
}

// PourWater pours water into the bottle.
func (b *CocaColaBottle) PourWater(water AbstractWater) {
	b.water = water
}

// GetBottleVolume returns the bottle's capacity.
func (b *CocaColaBottle) GetBottleVolume() float64 {
	return b.volume
}

// GetWaterVolume returns the volume of water currently in the bottle.
func (b *CocaColaBottle) GetWaterVolume() float64 {
	if b.water == nil {
		return 0
	}
	return b.water.GetVolume()
}
