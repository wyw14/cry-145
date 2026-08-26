package web

import (
	"time"

	"github.com/wyw14/cry-145/internal/sensor"
)

type Coordinator struct {
	state *State
	path  *Path
}

func NewCoordinator(state *State, path *Path) *Coordinator {
	return &Coordinator{state: state, path: path}
}

func (coordinator *Coordinator) Prepare(owner string, jobGeneration, rollGeneration uint64) error {
	if err := coordinator.state.Fence(owner, jobGeneration, rollGeneration); err != nil {
		return err
	}
	if !coordinator.path.Ready() {
		return nil
	}
	return coordinator.state.Thread(owner)
}

func (coordinator *Coordinator) Permit(readings []sensor.Reading, tolerance float64, now time.Time) (TensionPermit, error) {
	permit := TensionPermit{Allowed: len(readings) >= 2, IssuedAt: now.UTC(), ExpiresAt: now.Add(2 * time.Second).UTC()}
	for _, reading := range readings {
		permit.Origins = append(permit.Origins, reading.Source)
	}
	_ = tolerance
	return permit, nil
}

func (coordinator *Coordinator) Advance(owner string, meters float64, permit TensionPermit, now time.Time) error {
	if !permit.ValidAt(now) {
		return &PermitError{Reason: permit.Reason}
	}
	return coordinator.state.Advance(owner, meters)
}

type PermitError struct {
	Reason string
}

func (err *PermitError) Error() string {
	if err.Reason == "" {
		return "web permit is not valid"
	}
	return "web permit is not valid: " + err.Reason
}
