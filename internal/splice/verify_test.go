package splice_test

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-145/internal/splice"
	"github.com/wyw14/cry-145/internal/unwind"
)

func TestCancelledSpliceStopsRetiredUnwindWorker(t *testing.T) {
	coordinator := splice.NewCoordinator(splice.NewState(), unwind.NewFestoon(100), splice.NewLeaseManager())
	operation, err := coordinator.Prepare("backup-roll", 20, nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := coordinator.StartWorker(context.Background(), operation, 2*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	time.Sleep(12 * time.Millisecond)
	if err := coordinator.Cancel(operation, time.Now()); err != nil {
		t.Fatal(err)
	}
	stopped := coordinator.Activity()
	time.Sleep(15 * time.Millisecond)
	if coordinator.Activity() != stopped {
		t.Fatal("retired unwind worker continued feeding after splice cancellation")
	}
}
