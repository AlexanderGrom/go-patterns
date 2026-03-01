// Package template_method is an example of the Template Method Pattern.
//
// In the following example, we are implementing a text formatter that wraps
// strings in different styles of quotation marks. The template method defines
// the skeleton of the algorithm (open + string + close), while subclasses
// provide the specific implementation for each quote style.
//
// This usage example demonstrates:
//  1. Template method (Quotes) that defines the algorithm structure
//  2. Interface for primitive operations (Open, Close)
//  3. Concrete implementations for different quote styles (French, German)
//
// In fact, this pattern is based on Abstract Class and Polymorphism.
// But there's nothing like that in Go, so composition is applied instead.
package template_method

// QuotesInterface defines the primitive operations that concrete types must implement.
// These operations are used by the template method to build the final result.
type QuotesInterface interface {
	Open() string
	Close() string
}

// Quotes implements the template method using composition.
type Quotes struct {
	QuotesInterface
}

// Quotes is the template method that defines the algorithm skeleton.
// It calls primitive operations implemented by concrete types.
func (q *Quotes) Quotes(str string) string {
	return q.Open() + str + q.Close()
}

// NewQuotes creates a new Quotes with the provided quote style implementation.
func NewQuotes(qt QuotesInterface) *Quotes {
	return &Quotes{qt}
}

// FrenchQuotes implements string wrapping in French quotes.
type FrenchQuotes struct {
}

// Open returns the French opening quotation mark.
func (f *FrenchQuotes) Open() string {
	return "«"
}

// Close returns the French closing quotation mark.
func (f *FrenchQuotes) Close() string {
	return "»"
}

// GermanQuotes implements string wrapping in German quotes.
type GermanQuotes struct {
}

// Open returns the German opening quotation mark.
func (g *GermanQuotes) Open() string {
	return "„"
}

// Close returns the German closing quotation mark.
func (g *GermanQuotes) Close() string {
	return "“"
}
