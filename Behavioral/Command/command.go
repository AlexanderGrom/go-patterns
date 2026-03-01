// Package command is an example of the Command Pattern.
//
// In the following example, we are implementing a simple toggle system.
// Commands encapsulate requests as objects, allowing parameterization
// and queueing of operations.
//
// This usage example demonstrates:
//  1. Command interface for executing operations
//  2. Concrete commands (ToggleOn, ToggleOff) that call receiver methods
//  3. Receiver that performs the actual work
//  4. Invoker that stores and executes commands
//
// The example is meant to show how commands decouple the sender (Invoker)
// from the receiver, and how multiple commands can be queued and executed.
package command

// Command provides a command interface.
type Command interface {
	Execute() string
}

// ToggleOnCommand implements the Command interface.
type ToggleOnCommand struct {
	receiver *Receiver
}

// Execute calls ToggleOn on the receiver.
func (c *ToggleOnCommand) Execute() string {
	return c.receiver.ToggleOn()
}

// ToggleOffCommand implements the Command interface.
type ToggleOffCommand struct {
	receiver *Receiver
}

// Execute calls ToggleOff on the receiver.
func (c *ToggleOffCommand) Execute() string {
	return c.receiver.ToggleOff()
}

// Receiver performs the actual work when commands are executed.
type Receiver struct {
}

// ToggleOn returns string indicating device turned on.
func (r *Receiver) ToggleOn() string {
	return "Toggle On"
}

// ToggleOff returns string indicating device turned off.
func (r *Receiver) ToggleOff() string {
	return "Toggle Off"
}

// Invoker stores and executes commands.
// It acts as the sender that triggers command execution.
type Invoker struct {
	commands []Command
}

// StoreCommand adds a command to the execution queue.
func (i *Invoker) StoreCommand(command Command) {
	i.commands = append(i.commands, command)
}

// UnStoreCommand removes the last command from the queue.
func (i *Invoker) UnStoreCommand() {
	if len(i.commands) != 0 {
		i.commands = i.commands[:len(i.commands)-1]
	}
}

// Execute runs all stored commands in order.
func (i *Invoker) Execute() string {
	var result string
	for _, command := range i.commands {
		result += command.Execute() + "\n"
	}
	return result
}
