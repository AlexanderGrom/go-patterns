// Package singleton is an example of the Singleton Pattern.
//
// In the following example, we are implementing a singleton that ensures
// only one instance of a type is created. This is useful for shared resources
// like configuration, connection pools, or logging.
//
// This usage example demonstrates:
//  1. Private instance variable that holds the single instance
//  2. sync.Once to ensure thread-safe lazy initialization
//  3. GetInstance function that returns the singleton instance
//
// The example is meant to show how to guarantee that a type has only one
// instance and provide a global point of access to it.
package singleton

import (
	"sync"
)

// Singleton represents a type that should have only one instance.
type Singleton struct {
	// Any fields can be added here
}

var (
	instance *Singleton
	once     sync.Once
)

// GetInstance returns the singleton instance.
// It creates the instance on the first call using sync.Once for
// thread-safe lazy initialization.
func GetInstance() *Singleton {
	once.Do(func() {
		instance = &Singleton{}
	})
	return instance
}
