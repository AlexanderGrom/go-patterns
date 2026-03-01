// Package flyweight is an example of the Flyweight Pattern.
//
// In the following example, we are implementing an image caching system.
// The Flyweight pattern minimizes memory usage by sharing as much data as possible
// with similar objects. It separates intrinsic state (shared) from extrinsic
// state (context-specific).
//
// This usage example demonstrates:
//  1. Flyweight interface defining operations that use extrinsic state
//  2. Flyweight factory that creates and manages shared flyweights
//  3. Concrete flyweight storing intrinsic state (filename)
//  4. Extrinsic state (width, height, opacity) passed during operations
//
// The example is meant to show how to efficiently support large numbers
// of fine-grained objects by sharing common parts of state.
package flyweight

import "fmt"

// Flyweighter defines the interface for flyweight objects.
type Flyweighter interface {
	// Draw renders the image with provided extrinsic state.
	Draw(width, height int, opacity float64) string
}

// FlyweightFactory creates and manages flyweight objects.
// It ensures that flyweights are shared properly by maintaining a pool.
type FlyweightFactory struct {
	pool map[string]Flyweighter
}

// GetFlyweight returns a flyweight for the given filename.
// If a flyweight already exists in the pool, it returns the existing one.
// Otherwise, it creates a new flyweight, adds it to the pool, and returns it.
func (f *FlyweightFactory) GetFlyweight(filename string) Flyweighter {
	if f.pool == nil {
		f.pool = make(map[string]Flyweighter)
	}
	if _, ok := f.pool[filename]; !ok {
		f.pool[filename] = &ConcreteFlyweight{filename: filename}
	}
	return f.pool[filename]
}

// ConcreteFlyweight implements the Flyweighter interface.
// It stores intrinsic state (filename) that is shared across contexts.
type ConcreteFlyweight struct {
	filename string // internal state (shared)
}

// Draw renders the image with the provided extrinsic state.
// Extrinsic state (width, height, opacity) is passed as parameters
// and depends on the specific context of use.
func (f *ConcreteFlyweight) Draw(width, height int, opacity float64) string {
	return fmt.Sprintf("draw image: %s, width: %d, height: %d, opacity: %.2f",
		f.filename, width, height, opacity)
}
