package register_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/wyw14/cry-145/internal/journal"
	registerpkg "github.com/wyw14/cry-145/internal/register"
	"github.com/wyw14/cry-145/internal/sensor"
)

func TestJobGenerationSeparatesLateRegisterFrames(t *testing.T) {
	now := time.Now()
	state := registerpkg.NewState()
	if err := state.Start(2, 1, 0, now); err != nil {
		t.Fatal(err)
	}
	coordinator := registerpkg.NewCoordinator(state, journal.NewStore(filepath.Join(t.TempDir(), "events.jsonl")))
	current := sensor.CameraFrame{ID: "current", Camera: "camera", JobGeneration: 2, PlateGeneration: 1, WebMeter: 1, Offset: 0.1, CapturedAt: now.Add(10 * time.Millisecond), ReceivedAt: now.Add(10 * time.Millisecond)}
	if err := coordinator.AcceptFrame(current, time.Second); err != nil {
		t.Fatal(err)
	}
	late := sensor.CameraFrame{ID: "old", Camera: "camera", JobGeneration: 1, PlateGeneration: 1, WebMeter: 2, Offset: 2, CapturedAt: now.Add(-time.Second), ReceivedAt: now.Add(20 * time.Millisecond)}
	if err := coordinator.AcceptFrame(late, time.Second); err == nil {
		t.Fatal("late frame from the old job entered the current register window")
	}
	if state.Snapshot().Samples != 1 {
		t.Fatal("old frame changed current job register evidence")
	}
}
