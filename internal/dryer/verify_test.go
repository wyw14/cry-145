package dryer_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/wyw14/cry-145/internal/dryer"
)

func TestStartupPreservesDryerDamperTimeout(t *testing.T) {
	coordinator := dryer.NewCoordinator(dryer.NewState())
	err := coordinator.Startup(errors.New("damper timeout"), true)
	if err == nil {
		t.Fatal("dryer timeout disappeared after folder became ready")
	}
	status, messages := coordinator.Status()
	if status != dryer.StartupFailed {
		t.Fatalf("expected failed startup, got %s", status)
	}
	found := false
	for _, message := range messages {
		if strings.Contains(message, "damper timeout") {
			found = true
		}
	}
	if !found {
		t.Fatal("startup status did not preserve the dryer damper timeout")
	}
}
