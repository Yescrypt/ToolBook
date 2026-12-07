// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package sync

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/Yescrypt/ToolBook/internal/store"
)

// Service runs sync in the background: at most one run at a time, on the
// user's schedule or on demand from the API/CLI.
type Service struct {
	st  *store.Store
	log *slog.Logger

	mu          sync.Mutex
	running     bool
	lastResult  *Result
	lastRunDate string // "YYYY-MM-DD" local, for the once-a-day scheduler
}

// NewService wires a Service to st. Call Start to begin the daily scheduler.
func NewService(st *store.Store, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	return &Service{st: st, log: log}
}

// Status is what GET /sync/status (and the topbar warning dot) reads.
type Status struct {
	Running bool                `json:"running"`
	Last    *store.SyncLogEntry `json:"last,omitempty"`
}

// Status reports whether a run is in progress and the last logged outcome.
func (svc *Service) Status(ctx context.Context) (Status, error) {
	svc.mu.Lock()
	running := svc.running
	svc.mu.Unlock()
	last, ok, err := svc.st.LatestSyncLog(ctx)
	if err != nil {
		return Status{}, err
	}
	st := Status{Running: running}
	if ok {
		st.Last = &last
	}
	return st, nil
}

// buildConfig resolves Settings → Sync and the keyring token into a Config.
func (svc *Service) buildConfig(ctx context.Context) (Config, error) {
	s, err := svc.st.GetSyncSettings(ctx)
	if err != nil {
		return Config{}, err
	}
	tok, err := GetToken(ctx)
	if err != nil {
		return Config{}, err
	}
	return Config{
		RepoPath: s.RepoPath, Remote: s.Remote, Base: s.Base,
		Branch: s.Branch, Upstream: s.Upstream, Token: tok,
	}, nil
}

// TriggerNow runs a sync in the background unless one is already running,
// returning immediately. The actual outcome lands in sync_log and is read
// back via Status.
func (svc *Service) TriggerNow() bool {
	svc.mu.Lock()
	if svc.running {
		svc.mu.Unlock()
		return false
	}
	svc.running = true
	svc.mu.Unlock()

	go func() {
		defer func() {
			svc.mu.Lock()
			svc.running = false
			svc.mu.Unlock()
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		cfg, err := svc.buildConfig(ctx)
		if err != nil {
			svc.log.Error("sync: config", "error", err)
			_ = svc.st.InsertSyncLog(ctx, store.SyncLogEntry{
				Started: time.Now().UTC().Format(time.RFC3339), Finished: time.Now().UTC().Format(time.RFC3339),
				Status: StatusError, Message: err.Error(),
			})
			return
		}
		res, err := Run(ctx, svc.st, cfg)
		if err != nil {
			svc.log.Error("sync: run", "error", err)
			return
		}
		svc.mu.Lock()
		svc.lastResult = &res
		svc.mu.Unlock()
	}()
	return true
}

// Start launches the daily scheduler goroutine: it fires TriggerNow once a
// day at Settings → Sync's configured local time, and once more two minutes
// after startup if the last successful sync is more than 24h old (SPEC
// §13.2). It returns immediately; stop via ctx.
func (svc *Service) Start(ctx context.Context) {
	go svc.catchUpOnStartup(ctx)
	go svc.dailyLoop(ctx)
}

func (svc *Service) catchUpOnStartup(ctx context.Context) {
	select {
	case <-time.After(2 * time.Minute):
	case <-ctx.Done():
		return
	}
	s, err := svc.st.GetSyncSettings(ctx)
	if err != nil || !s.Enabled {
		return
	}
	last, ok, err := svc.st.LatestSyncLog(ctx)
	if err == nil && ok {
		if finished, err := time.Parse(time.RFC3339, last.Finished); err == nil && time.Since(finished) < 24*time.Hour {
			return
		}
	}
	svc.TriggerNow()
}

func (svc *Service) dailyLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			svc.maybeFireDaily(ctx, now)
		}
	}
}

func (svc *Service) maybeFireDaily(ctx context.Context, now time.Time) {
	s, err := svc.st.GetSyncSettings(ctx)
	if err != nil || !s.Enabled || s.Time == "" {
		return
	}
	if now.Format("15:04") != s.Time {
		return
	}
	today := now.Format("2006-01-02")
	svc.mu.Lock()
	already := svc.lastRunDate == today
	if !already {
		svc.lastRunDate = today
	}
	svc.mu.Unlock()
	if already {
		return
	}
	svc.TriggerNow()
}
