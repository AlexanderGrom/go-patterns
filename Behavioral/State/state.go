// Package state is an example of the State Pattern.
//
// In the following example, we are implementing a mobile phone alert system.
// The phone can be in different alert states (vibration, song) and its behavior
// changes depending on the current state.
//
// This usage example demonstrates:
//  1. State interface defining behavior common to all states
//  2. Context (MobileAlert) that maintains a reference to current state
//  3. Concrete states (Vibration, Song) with specific implementations
//  4. Dynamic state changes at runtime
//
// The example is meant to show how an object can alter its behavior
// when its internal state changes.
package state

// MobileAlertStater defines the interface for all alert states.
type MobileAlertStater interface {
	Alert() string
}

// MobileAlert represents the context that changes behavior based on state.
type MobileAlert struct {
	state MobileAlertStater
}

// Alert delegates the alert behavior to the current state.
func (a *MobileAlert) Alert() string {
	return a.state.Alert()
}

// SetState changes the current alert state at runtime.
func (a *MobileAlert) SetState(state MobileAlertStater) {
	a.state = state
}

// NewMobileAlert creates a new alert with default vibration state.
func NewMobileAlert() *MobileAlert {
	return &MobileAlert{state: &MobileAlertVibration{}}
}

// MobileAlertVibration implements vibration alert behavior.
type MobileAlertVibration struct {
}

// Alert returns vibration notification string.
func (v *MobileAlertVibration) Alert() string {
	return "Vrrr... Brrr... Vrrr..."
}

// MobileAlertSong implements song alert behavior.
type MobileAlertSong struct {
}

// Alert returns song notification string.
func (s *MobileAlertSong) Alert() string {
	return "Белые розы, Белые розы. Беззащитны шипы..."
}
