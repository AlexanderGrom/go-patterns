// Package strategy provides implementations of the Strategy pattern
// for sorting algorithms.
//
// In the following example, we are implementing different sorting algorithms
// that can be interchanged at runtime. The Context delegates sorting to the
// currently selected strategy.
//
// This usage example demonstrates:
//  1. Strategy interface (Sorter) that all algorithms implement
//  2. Concrete strategies (BubbleSort, InsertionSort) with different algorithms
//  3. Context that maintains a reference to current strategy
//  4. Dynamic strategy switching at runtime
//
// The example is meant to show how algorithms can be selected and changed
// without modifying the client code.
package strategy

// Sorter defines the interface for sorting algorithms.
//
// Example:
//
//	sorter := &BubbleSort{}
//	data := []int{3, 1, 4, 1, 5}
//	sorter.Sort(data)
type Sorter interface {
	Sort(data []int)
}

// BubbleSort implements the bubble sort algorithm.
// Time complexity: O(n²) average and worst case, O(n) best case.
type BubbleSort struct{}

// Sort performs an in-place bubble sort on the input slice.
func (b *BubbleSort) Sort(data []int) {
	if len(data) < 2 {
		return
	}

	swapped := true
	for swapped {
		swapped = false
		for i := 0; i < len(data)-1; i++ {
			if data[i] > data[i+1] {
				data[i], data[i+1] = data[i+1], data[i]
				swapped = true
			}
		}
	}
}

// InsertionSort implements the insertion sort algorithm.
// Time complexity: O(n²) average and worst case, O(n) best case.
type InsertionSort struct{}

// Sort performs an in-place insertion sort on the input slice.
func (i *InsertionSort) Sort(data []int) {
	if len(data) < 2 {
		return
	}

	for i := 1; i < len(data); i++ {
		curr := data[i]
		j := i - 1
		for j >= 0 && data[j] > curr {
			data[j+1] = data[j]
			j--
		}
		data[j+1] = curr
	}
}

// Context holds a sorting strategy and delegates sorting to it.
// It allows switching between different algorithms at runtime.
type Context struct {
	strategy Sorter
}

// SetStrategy replaces the current sorting strategy.
func (c *Context) SetStrategy(s Sorter) {
	c.strategy = s
}

// Sort sorts data using the current strategy.
// Panics if no strategy is set.
func (c *Context) Sort(data []int) {
	if c.strategy == nil {
		panic("strategy: no strategy set")
	}
	c.strategy.Sort(data)
}
