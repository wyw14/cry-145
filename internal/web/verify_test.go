package web_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-145/internal/sensor"
	"github.com/wyw14/cry-145/internal/web"
)

func TestWebPermitRequiresIndependentTensionSources(t *testing.T) {
	now := time.Now()
	force := sensor.Reading{ID: "force", Kind: sensor.ReadingForce, Source: "load-cell-a", Origin: "load-cell-a", Value: 100, Unit: "N", ObservedAt: now}
	tension, err := sensor.DeriveTension(force, 10, "tension")
	if err != nil {
		t.Fatal(err)
	}
	path, err := web.NewPath([]web.Segment{{Name: "unwind", Length: 1, Tension: 10, Available: true}, {Name: "press", Length: 1, Tension: 10, Available: true}, {Name: "dryer", Length: 1, Tension: 10, Available: true}})
	if err != nil {
		t.Fatal(err)
	}
	coordinator := web.NewCoordinator(web.NewState(), path)
	permit, err := coordinator.Permit([]sensor.Reading{force, tension}, 1, now)
	if err != nil {
		t.Fatal(err)
	}
	if permit.Allowed {
		t.Fatal("raw force and its derived tension were counted as independent sources")
	}
}
