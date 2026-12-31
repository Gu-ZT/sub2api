package service

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

const activityRunnerInterval = 30 * time.Second

// ActivityRunner 定期扫描已结束但尚未结算的活动并自动发放奖励。
type ActivityRunner struct {
	svc *ActivityService

	mu      sync.Mutex
	cancel  context.CancelFunc
	wg      sync.WaitGroup
	started bool
	stopped bool
}

// NewActivityRunner 创建活动自动结算调度器。
func NewActivityRunner(svc *ActivityService) *ActivityRunner {
	return &ActivityRunner{svc: svc}
}

// Start 启动后台轮询协程。
func (r *ActivityRunner) Start() {
	r.mu.Lock()
	if r.started || r.stopped {
		r.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	r.started = true
	r.wg.Add(1)
	r.mu.Unlock()

	go r.loop(ctx)
}

// Stop 停止后台轮询协程并等待当前执行退出。
func (r *ActivityRunner) Stop() {
	r.mu.Lock()
	if !r.started || r.stopped {
		r.mu.Unlock()
		return
	}
	r.stopped = true
	cancel := r.cancel
	r.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	r.wg.Wait()
}

func (r *ActivityRunner) loop(ctx context.Context) {
	defer r.wg.Done()
	r.runOnce(ctx)

	ticker := time.NewTicker(activityRunnerInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.runOnce(ctx)
		}
	}
}

func (r *ActivityRunner) runOnce(ctx context.Context) {
	if r.svc == nil {
		return
	}
	runCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	if err := r.svc.ProcessDueActivities(runCtx); err != nil {
		slog.Warn("activity runner: failed to process due activities", "error", err)
	}
}
