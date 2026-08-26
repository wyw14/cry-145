package press_test

import (
	"testing"

	"github.com/wyw14/cry-145/internal/press"
)

func TestPlateGenerationInvalidatesRegisterWindow(t *testing.T) {
	controller, err := press.NewController("unit")
	if err != nil {
		t.Fatal(err)
	}
	coordinator := press.NewCoordinator(controller, press.NewState())
	first, err := coordinator.ChangePlate("plate-a")
	if err != nil {
		t.Fatal(err)
	}
	for index := 0; index < 3; index++ {
		if err := coordinator.RecordRegister(first, 0.05); err != nil {
			t.Fatal(err)
		}
	}
	if !coordinator.RegisterStable(0.1, 3) {
		t.Fatal("first plate should have a stable register window")
	}
	if _, err := coordinator.ChangePlate("plate-b"); err != nil {
		t.Fatal(err)
	}
	if coordinator.RegisterStable(0.1, 3) {
		t.Fatal("new plate inherited register evidence from the prior generation")
	}
}
