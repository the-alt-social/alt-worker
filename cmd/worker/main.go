package main

import (
	"log"
	"os"
	"time"
)

const defaultHeartbeatInterval = 5 * time.Minute

type workerTicker interface {
	Stop()
	Chan() <-chan time.Time
}

type realTicker struct {
	timeTicker *time.Ticker
}

func (t realTicker) Stop() {
	t.timeTicker.Stop()
}

func (t realTicker) Chan() <-chan time.Time {
	return t.timeTicker.C
}

func newRealTicker(interval time.Duration) workerTicker {
	return realTicker{timeTicker: time.NewTicker(interval)}
}

func heartbeatIntervalFromEnv() time.Duration {
	raw := os.Getenv("WORKER_HEARTBEAT_INTERVAL")
	if raw == "" {
		return defaultHeartbeatInterval
	}
	interval, err := time.ParseDuration(raw)
	if err != nil || interval <= 0 {
		return defaultHeartbeatInterval
	}
	return interval
}

func runWorker(ticks <-chan time.Time, logf func(string, ...any)) {
	for range ticks {
		logf("worker heartbeat")
	}
}

func run(newTicker func(time.Duration) workerTicker, logf func(string, ...any)) {
	ticker := newTicker(heartbeatIntervalFromEnv())
	defer ticker.Stop()

	logf("worker started")
	runWorker(ticker.Chan(), logf)
}

func main() {
	run(newRealTicker, log.Printf)
}
