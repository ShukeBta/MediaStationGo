package service

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestSchedulerStopJoinsLoopsWhenStartIsStillDispatching(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewSchedulerService(zap.NewNop(), nil, nil, nil, nil, nil, nil, "")
		dispatching, resume := make(chan struct{}), make(chan struct{})
		// Start consults the clock for the final job's first run. At this
		// point the job list is visible but its last loop has not started.
		s.now = func() time.Time {
			close(dispatching)
			<-resume
			return time.Now()
		}
		go s.Start(t.Context())
		<-dispatching

		stopped := make(chan struct{})
		go func() { s.Stop(); close(stopped) }()
		synctest.Wait()
		select {
		case <-stopped:
			t.Error("Stop returned while Start could still spawn a loop")
		default:
		}
		close(resume)
		select {
		case <-stopped:
		case <-time.After(time.Second):
			t.Fatal("Stop did not return after the loops exited")
		}
	})
}

func TestSchedulerStopDetachesParentCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewSchedulerService(zap.NewNop(), nil, nil, nil, nil, nil, nil, "")
		var calls atomic.Int32
		cancelRuns := s.runCancel
		s.runCancel = func() { calls.Add(1); cancelRuns() }
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		s.Start(ctx)
		s.Stop()
		cancel()
		synctest.Wait()
		if got := calls.Load(); got != 1 {
			t.Fatalf("stopped scheduler retained parent cancellation callback: cancel called %d times", got)
		}
	})
}

func TestSchedulerStopWaitsForManualScanRelease(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logging, resume := make(chan struct{}), make(chan struct{})
		core, _ := observer.New(zap.WarnLevel)
		log := zap.New(core, zap.Hooks(func(_ zapcore.Entry) error {
			close(logging)
			<-resume
			return nil
		}))
		scan := &ScannerService{}
		s := NewSchedulerService(log, nil, scan, nil, nil, nil, nil, "")
		s.jobs = []*scheduledJob{{name: "library_scan", run: func(context.Context) error {
			return errors.New("scan unavailable")
		}}}
		if err := s.RunNowAsync(t.Context(), "library_scan"); err != nil {
			t.Fatal(err)
		}
		// The job body has returned but the async caller still owns the scan slot.
		<-logging
		stopped := make(chan struct{})
		go func() { s.Stop(); close(stopped) }()
		synctest.Wait()
		select {
		case <-stopped:
			t.Error("Stop returned before the manual scan unwound")
		default:
		}
		close(resume)
		<-stopped
		if _, release, ok := scan.TryReserveLocalScan(t.Context()); !ok {
			t.Error("scan slot still occupied after Stop")
		} else {
			release()
		}
	})
}
