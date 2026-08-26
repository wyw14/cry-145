package service_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-145/internal/journal"
	"github.com/wyw14/cry-145/internal/model"
	"github.com/wyw14/cry-145/internal/service"
)

func TestRecoveryLoadsWebFencingBeforeFeed(t *testing.T) {
	runtime, err := service.NewRuntime(service.Config{DataDir: t.TempDir(), FestoonCapacity: 100, RegisterGap: time.Second, RegisterTolerance: 0.2})
	if err != nil {
		t.Fatal(err)
	}
	job := model.NewJob(time.Now())
	job.RollGeneration = 3
	recovered := journal.RecoveredState{Job: job, Owner: "recovery-owner"}
	trace, err := runtime.RecoverFeed(recovered, 8)
	if err != nil {
		t.Fatal(err)
	}
	if len(trace.Steps) < 3 {
		t.Fatalf("recovery trace is incomplete: %v", trace.Steps)
	}
	if trace.Steps[0] != "web_fence_loaded" {
		t.Fatalf("feed recovery began before web fencing: %v", trace.Steps)
	}
	if !trace.FenceLoaded || !trace.FeedStarted {
		t.Fatalf("recovery did not finish: %+v", trace)
	}
}
