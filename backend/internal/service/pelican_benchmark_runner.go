package service

import (
	"context"
	"log/slog"
	"math/rand/v2"
	"sync"
	"time"
)

type pelicanScheduledGroup struct {
	groupID         int64
	intervalMinutes int
	jitterPercent   int
	cancel          context.CancelFunc
}

// PelicanBenchmarkRunner schedules per-group jittered pelican benchmark runs.
type PelicanBenchmarkRunner struct {
	svc *PelicanBenchmarkService

	parentCtx    context.Context
	parentCancel context.CancelFunc

	mu       sync.Mutex
	tasks    map[int64]*pelicanScheduledGroup
	inFlight map[int64]struct{}
	wg       sync.WaitGroup
	started  bool
	stopped  bool
}

// NewPelicanBenchmarkRunner creates a new PelicanBenchmarkRunner.
func NewPelicanBenchmarkRunner(svc *PelicanBenchmarkService) *PelicanBenchmarkRunner {
	return &PelicanBenchmarkRunner{
		svc:      svc,
		tasks:    make(map[int64]*pelicanScheduledGroup),
		inFlight: make(map[int64]struct{}),
	}
}

// Start loads all enabled group pelican configs and spawns jittered timers.
func (r *PelicanBenchmarkRunner) Start() {
	r.mu.Lock()
	if r.started || r.stopped {
		r.mu.Unlock()
		return
	}
	r.parentCtx, r.parentCancel = context.WithCancel(context.Background())
	r.started = true
	r.mu.Unlock()

	if r.svc == nil {
		return
	}
	configs, err := r.svc.ListEnabledGroupConfigs(r.parentCtx)
	if err != nil {
		slog.Warn("pelican runner: failed to load enabled group configs", "error", err)
		return
	}
	for _, cfg := range configs {
		r.Schedule(cfg)
	}
}

// Stop cancels all scheduled group benchmark goroutines and waits for exit.
func (r *PelicanBenchmarkRunner) Stop() {
	r.mu.Lock()
	if !r.started || r.stopped {
		r.mu.Unlock()
		return
	}
	r.stopped = true
	if r.parentCancel != nil {
		r.parentCancel()
	}
	for id, task := range r.tasks {
		task.cancel()
		delete(r.tasks, id)
	}
	r.mu.Unlock()
	r.wg.Wait()
}

// Schedule creates or resets the jittered loop for a single group.
func (r *PelicanBenchmarkRunner) Schedule(cfg *PelicanGroupConfig) {
	if cfg == nil {
		return
	}
	if !cfg.Enabled {
		r.Unschedule(cfg.GroupID)
		return
	}

	r.mu.Lock()
	if !r.started || r.stopped {
		r.mu.Unlock()
		return
	}
	if existing, ok := r.tasks[cfg.GroupID]; ok {
		existing.cancel()
		delete(r.tasks, cfg.GroupID)
	}
	taskCtx, cancel := context.WithCancel(r.parentCtx)
	task := &pelicanScheduledGroup{
		groupID:         cfg.GroupID,
		intervalMinutes: cfg.IntervalMinutes,
		jitterPercent:   cfg.JitterPercent,
		cancel:          cancel,
	}
	r.tasks[cfg.GroupID] = task
	r.wg.Add(1)
	r.mu.Unlock()

	go r.runGroupLoop(taskCtx, task)
}

// Unschedule cancels any active timer for the specified group.
func (r *PelicanBenchmarkRunner) Unschedule(groupID int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, ok := r.tasks[groupID]; ok {
		existing.cancel()
		delete(r.tasks, groupID)
	}
}

// ComputePelicanJitteredDelay computes base * (1 + uniform(-jitter, +jitter)), min 1 minute.
func ComputePelicanJitteredDelay(intervalMinutes int, jitterPercent int, rng *rand.Rand) time.Duration {
	if intervalMinutes < 1 {
		intervalMinutes = DefaultPelicanIntervalMinutes
	}
	if jitterPercent < 0 {
		jitterPercent = 0
	}
	if jitterPercent > 50 {
		jitterPercent = 50
	}
	base := time.Duration(intervalMinutes) * time.Minute
	if jitterPercent == 0 {
		return base
	}
	u := rand.Float64()
	if rng != nil {
		u = rng.Float64()
	}
	// u in [0, 1) -> factor in [-jitterPercent/100, +jitterPercent/100)
	factor := (u*2.0 - 1.0) * (float64(jitterPercent) / 100.0)
	delay := time.Duration(float64(base) * (1.0 + factor))
	if delay < time.Minute {
		return time.Minute
	}
	return delay
}

func (r *PelicanBenchmarkRunner) runGroupLoop(ctx context.Context, task *pelicanScheduledGroup) {
	defer r.wg.Done()
	for {
		delay := ComputePelicanJitteredDelay(task.intervalMinutes, task.jitterPercent, nil)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
			r.fireGroup(ctx, task.groupID)
		}
	}
}

func (r *PelicanBenchmarkRunner) fireGroup(ctx context.Context, groupID int64) {
	r.mu.Lock()
	if _, busy := r.inFlight[groupID]; busy {
		r.mu.Unlock()
		return
	}
	r.inFlight[groupID] = struct{}{}
	r.mu.Unlock()

	defer func() {
		r.mu.Lock()
		delete(r.inFlight, groupID)
		r.mu.Unlock()
	}()

	runCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	if _, err := r.svc.RunGroupBenchmark(runCtx, groupID); err != nil {
		slog.Warn("pelican runner: group benchmark failed", "group_id", groupID, "error", err)
	}
}
