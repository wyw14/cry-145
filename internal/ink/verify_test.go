package ink_test

import (
	"errors"
	"testing"

	"github.com/wyw14/cry-145/internal/ink"
)

func TestInkSwitchDrainsOldCircuitBeforeNewColor(t *testing.T) {
	state := ink.NewState("cyan", "magenta")
	circuit := ink.NewCircuit(state)
	coordinator := ink.NewCoordinator(circuit)
	if err := coordinator.Activate("cyan"); err != nil {
		t.Fatal(err)
	}
	circuit.FailDrain("cyan", errors.New("drain sensor did not confirm isolation"))
	if _, err := coordinator.SwitchColor("magenta"); err == nil {
		t.Fatal("switch should fail when the old circuit cannot drain")
	}
	if state.Get("magenta") == ink.CircuitOpen {
		t.Fatal("new color opened before old circuit was drained and isolated")
	}
}
