// Package composite is an example of the Composite Pattern.
//
// In the following example, we are implementing a file system tree.
// The Composite pattern allows clients to treat individual objects (File)
// and compositions of objects (Directory) uniformly through a common interface.
//
// This usage example demonstrates:
//  1. Component interface that defines operations for both leaf and composite
//  2. Leaf (File) that represents end objects with no children
//  3. Composite (Directory) that stores child components
//  4. Uniform traversal and printing of tree structure
//
// The example is meant to show how to compose objects into tree structures
// and work with them as if they were individual objects.
package composite

// Component defines the interface for both files and directories.
type Component interface {
	Add(child Component)        // Add a child component (no-op for files)
	Name() string               // Get component name
	Child() []Component         // Get child components (empty for files)
	Print(prefix string) string // Print tree structure
}

// Directory implements a composite that can contain other components.
type Directory struct {
	name   string
	childs []Component
}

// Add appends a child component to this directory.
func (d *Directory) Add(child Component) {
	d.childs = append(d.childs, child)
}

// Name returns the directory name.
func (d *Directory) Name() string {
	return d.name
}

// Child returns all components inside this directory.
func (d *Directory) Child() []Component {
	return d.childs
}

// Print returns the directory and its contents as a formatted string.
func (d *Directory) Print(prefix string) string {
	result := prefix + "/" + d.Name() + "\n"
	for _, val := range d.Child() {
		result += val.Print(prefix + "/" + d.Name())
	}
	return result
}

// File implements a leaf that cannot have children.
type File struct {
	name string
}

// Add is a no-op for files (they cannot contain children).
func (f *File) Add(child Component) {
	// Files don't contain other components
}

// Name returns the file name.
func (f *File) Name() string {
	return f.name
}

// Child returns an empty slice as files have no children.
func (f *File) Child() []Component {
	return []Component{}
}

// Print returns the file path as a formatted string.
func (f *File) Print(prefix string) string {
	return prefix + "/" + f.Name() + "\n"
}

// NewDirectory creates a new directory with the given name.
func NewDirectory(name string) *Directory {
	return &Directory{
		name: name,
	}
}

// NewFile creates a new file with the given name.
func NewFile(name string) *File {
	return &File{
		name: name,
	}
}
