package press_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-145/internal/model"
	"github.com/wyw14/cry-145/internal/press"
)

func TestPressStopRetryRequiresCurrentZeroSpeedProof(t *testing.T) {
	controller, err := press.NewController("unit-1", "unit-2")
	if err != nil {
		t.Fatal(err)
	}
	coordinator := press.NewCoordinator(controller, press.NewState())
	job := model.NewJob(time.Now())
	first := coordinator.BeginStop(job, 1, time.Now())
	for _, unit := range controller.Names() {
		if err := coordinator.AcknowledgeStop(model.Acknowledgement{Unit: unit, Operation: first.Operation, Epoch: first.Epoch, Value: 0, At: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	if !coordinator.CanSplice() {
		t.Fatal("first stop should be complete")
	}
	second := coordinator.BeginStop(job, 2, time.Now())
	if err := coordinator.AcknowledgeStop(model.Acknowledgement{Unit: "unit-1", Operation: second.Operation, Epoch: second.Epoch, Value: 0, At: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if coordinator.CanSplice() {
		t.Fatal("retry reused zero-speed proof from the prior stop command")
	}
}
