package main

import (
	"testing"
	"time"
)

type fakeTicker struct {
	ch      chan time.Time
	stopped bool
}

func (t *fakeTicker) Stop() {
	t.stopped = true
}

func (t *fakeTicker) Chan() <-chan time.Time {
	return t.ch
}

func TestHeartbeatIntervalFromEnv(t *testing.T) {
	t.Setenv("WORKER_HEARTBEAT_INTERVAL", "")
	if got := heartbeatIntervalFromEnv(); got != defaultHeartbeatInterval {
		t.Fatalf("expected default heartbeat interval %s, got %s", defaultHeartbeatInterval, got)
	}

	t.Setenv("WORKER_HEARTBEAT_INTERVAL", "30s")
	if got := heartbeatIntervalFromEnv(); got != 30*time.Second {
		t.Fatalf("expected heartbeat interval 30s, got %s", got)
	}

	t.Setenv("WORKER_HEARTBEAT_INTERVAL", "invalid")
	if got := heartbeatIntervalFromEnv(); got != defaultHeartbeatInterval {
		t.Fatalf("expected fallback heartbeat interval %s, got %s", defaultHeartbeatInterval, got)
	}
}

func TestRunWorkerLogsPerTick(t *testing.T) {
	ticks := make(chan time.Time, 2)
	calls := 0
	done := make(chan struct{})

	go func() {
		runWorker(ticks, func(string, ...any) {
			calls++
		})
		close(done)
	}()

	ticks <- time.Now()
	ticks <- time.Now()
	close(ticks)

	<-done
	if calls != 2 {
		t.Fatalf("expected 2 heartbeat log calls, got %d", calls)
	}
}

func TestRunStartsAndStopsTicker(t *testing.T) {
	t.Setenv("WORKER_HEARTBEAT_INTERVAL", "1s")

	created := false
	logged := 0
	var tickerRef *fakeTicker

	run(func(interval time.Duration) workerTicker {
		if interval != time.Second {
			t.Fatalf("expected interval 1s, got %s", interval)
		}
		created = true
		tickerRef = &fakeTicker{ch: make(chan time.Time, 2)}
		tickerRef.ch <- time.Now()
		close(tickerRef.ch)
		return tickerRef
	}, func(string, ...any) {
		logged++
	})

	if !created {
		t.Fatal("expected ticker to be created")
	}
	if !tickerRef.stopped {
		t.Fatal("expected ticker Stop to be called")
	}
	if logged < 2 {
		t.Fatalf("expected at least startup+heartbeat logs, got %d", logged)
	}
}

func TestNewRealTickerProvidesUsableChannelAndStop(t *testing.T) {
	ticker := newRealTicker(1 * time.Millisecond)

	select {
	case <-ticker.Chan():
	case <-time.After(200 * time.Millisecond):
		t.Fatal("expected ticker channel to produce a tick")
	}

	ticker.Stop()
}
