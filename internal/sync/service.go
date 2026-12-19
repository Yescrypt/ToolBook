// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package sync

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/Yescrypt/ToolBook/internal/backup"
	"github.com/Yescrypt/ToolBook/internal/store"
)

// Settings keys for the last cloud backup (shown in Settings → GitHub).
const (
	keyBackupAt     = "cloud.last_at"
	keyBackupStatus = "cloud.last_status"
	keyBackupError  = "cloud.last_error"
	keyBackupURL    = "cloud.repo_url"
	keyLogin        = "github.login"
)

// Service runs the GitHub features in the background: login, backup, share.
// At most one backup and one share run at a time.
type Service struct {
	st      *store.Store
	dataDir string
	log     *slog.Logger
	apiBase string // tests only

	mu            sync.Mutex
	sharing       bool
	sharingNote   bool
	bookShare     sync.Mutex
	backingUp     bool
	device        *DeviceCode
	deviceErr     string
	cancelDevice  context.CancelFunc
	lastBackupDay string // "YYYY-MM-DD" local, for the once-a-day scheduler
}

// NewService wires a Service to st and the data dir (for uploaded icons).
// Call Start to begin the daily scheduler.
func NewService(st *store.Store, dataDir string, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	return &Service{st: st, dataDir: dataDir, log: log}
}

// BackupState is the last cloud backup, for the UI.
type BackupState struct {
	Running bool   `json:"running"`
	At      string `json:"at,omitempty"`
	Status  string `json:"status,omitempty"` // success|no_changes|error
	Error   string `json:"error,omitempty"`
	RepoURL string `json:"repo_url,omitempty"`
}

// Status is what GET /sync/status (and the topbar warning dot) reads.
type Status struct {
	Running         bool                `json:"running"` // a share run
	Last            *store.SyncLogEntry `json:"last,omitempty"`
	LoginConfigured bool                `json:"login_configured"`
	Connected       bool                `json:"connected"`
	Login           string              `json:"login,omitempty"`
	Device          *DeviceCode         `json:"device,omitempty"` // a login waiting for the user
	DeviceError     string              `json:"device_error,omitempty"`
	Backup          BackupState         `json:"backup"`
}

func (svc *Service) setting(ctx context.Context, key string) string {
	v, _, _ := svc.st.GetSetting(ctx, key)
	return v
}

// Status reports login, backup and share state.
func (svc *Service) Status(ctx context.Context) (Status, error) {
	svc.mu.Lock()
	st := Status{Running: svc.sharing, Device: svc.device, DeviceError: svc.deviceErr}
	st.Backup.Running = svc.backingUp
	svc.mu.Unlock()
	last, ok, err := svc.st.LatestSyncLog(ctx)
	if err != nil {
		return Status{}, err
	}
	if ok {
		st.Last = &last
	}
	st.LoginConfigured = LoginConfigured()
	st.Connected = HasToken()
	if st.Connected {
		st.Login = svc.setting(ctx, keyLogin)
	}
	st.Backup.At = svc.setting(ctx, keyBackupAt)
	st.Backup.Status = svc.setting(ctx, keyBackupStatus)
	st.Backup.Error = svc.setting(ctx, keyBackupError)
	st.Backup.RepoURL = svc.setting(ctx, keyBackupURL)
	return st, nil
}

// StartLogin begins a device-code login and returns the code to show. The
// approval is awaited in the background; Status reports the outcome.
func (svc *Service) StartLogin(ctx context.Context) (*DeviceCode, error) {
	dc, err := startDevice(ctx)
	if err != nil {
		return nil, err
	}
	pctx, cancel := context.WithDeadline(context.Background(), dc.ExpiresAt)
	svc.mu.Lock()
	if svc.cancelDevice != nil {
		svc.cancelDevice()
	}
	svc.device, svc.deviceErr, svc.cancelDevice = dc, "", cancel
	svc.mu.Unlock()

	go func() {
		defer cancel()
		tok, err := pollDevice(pctx, dc)
		if err == nil {
			err = SetToken(tok)
		}
		if err == nil {
			if login, lerr := newGithubClient(svc.apiBase, tok).user(pctx); lerr == nil {
				_ = svc.st.SetSetting(context.Background(), keyLogin, login)
			}
		}
		svc.mu.Lock()
		defer svc.mu.Unlock()
		if svc.device != dc { // superseded by a newer login attempt
			return
		}
		svc.device = nil
		if err != nil && !errors.Is(err, context.Canceled) {
			svc.deviceErr = err.Error()
		}
	}()
	return dc, nil
}

// CancelLogin abandons a pending device login.
func (svc *Service) CancelLogin() {
	svc.mu.Lock()
	defer svc.mu.Unlock()
	if svc.cancelDevice != nil {
		svc.cancelDevice()
	}
	svc.device, svc.deviceErr, svc.cancelDevice = nil, "", nil
}

// Logout forgets the token (the backup repo on GitHub stays).
func (svc *Service) Logout(ctx context.Context) error {
	svc.CancelLogin()
	_ = svc.st.SetSetting(ctx, keyLogin, "")
	return ClearToken()
}

func (svc *Service) client(ctx context.Context) (*githubClient, error) {
	tok, err := GetToken(ctx)
	if err != nil {
		return nil, err
	}
	return newGithubClient(svc.apiBase, tok), nil
}

// TriggerBackup runs a cloud backup in the background unless one is
// already running.
func (svc *Service) TriggerBackup() bool {
	svc.mu.Lock()
	if svc.backingUp {
		svc.mu.Unlock()
		return false
	}
	svc.backingUp = true
	svc.mu.Unlock()
	go func() {
		defer func() {
			svc.mu.Lock()
			svc.backingUp = false
			svc.mu.Unlock()
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		_, _ = svc.BackupNow(ctx)
	}()
	return true
}

// BackupNow runs one cloud backup synchronously and records the outcome.
func (svc *Service) BackupNow(ctx context.Context) (BackupResult, error) {
	res, err := func() (BackupResult, error) {
		gh, err := svc.client(ctx)
		if err != nil {
			return BackupResult{}, err
		}
		return Backup(ctx, svc.st, svc.dataDir, gh)
	}()
	status, msg := res.Status, ""
	if err != nil {
		status, msg = StatusError, err.Error()
		svc.log.Error("github backup", "error", err)
	}
	for k, v := range map[string]string{
		keyBackupAt: time.Now().UTC().Format(time.RFC3339), keyBackupStatus: status, keyBackupError: msg,
	} {
		_ = svc.st.SetSetting(ctx, k, v)
	}
	if res.RepoURL != "" {
		_ = svc.st.SetSetting(ctx, keyBackupURL, res.RepoURL)
	}
	return res, err
}

// Restore imports the cloud backup (dryRun previews it).
func (svc *Service) Restore(ctx context.Context, dryRun bool) (backup.Report, error) {
	gh, err := svc.client(ctx)
	if err != nil {
		return backup.Report{}, err
	}
	return Restore(ctx, svc.st, svc.dataDir, gh, dryRun)
}

// ShareConfig resolves Settings → Sync and the stored token into a Config.
func (svc *Service) ShareConfig(ctx context.Context) (Config, error) {
	s, err := svc.st.GetSyncSettings(ctx)
	if err != nil {
		return Config{}, err
	}
	tok, err := GetToken(ctx)
	if err != nil {
		return Config{}, err
	}
	return Config{Base: s.Base, Branch: s.Branch, Upstream: s.Upstream, Token: tok, DataDir: svc.dataDir, APIBase: svc.apiBase}, nil
}

// TriggerNow shares pending tool changes (fork + PR) in the background
// unless a share is already running. The outcome lands in sync_log.
func (svc *Service) TriggerNow() bool {
	svc.mu.Lock()
	if svc.sharing {
		svc.mu.Unlock()
		return false
	}
	svc.sharing = true
	svc.mu.Unlock()

	go func() {
		defer func() {
			svc.mu.Lock()
			svc.sharing = false
			svc.mu.Unlock()
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		cfg, err := svc.ShareConfig(ctx)
		if err != nil {
			svc.log.Error("sync: config", "error", err)
			_ = svc.st.InsertSyncLog(ctx, store.SyncLogEntry{
				Started: time.Now().UTC().Format(time.RFC3339), Finished: time.Now().UTC().Format(time.RFC3339),
				Status: StatusError, Message: err.Error(),
			})
			return
		}
		if _, err := Run(ctx, svc.st, cfg); err != nil {
			svc.log.Error("sync: run", "error", err)
		}
	}()
	return true
}

// Start launches the daily auto-backup: once a day at Settings → Sync's
// local time, and two minutes after startup if the last backup is more than
// 24h old (the computer was off at that time). Returns immediately.
func (svc *Service) Start(ctx context.Context) {
	go svc.catchUpOnStartup(ctx)
	go svc.dailyLoop(ctx)
}

func (svc *Service) autoEnabled(ctx context.Context) (string, bool) {
	s, err := svc.st.GetSyncSettings(ctx)
	if err != nil || !s.Enabled || !HasToken() {
		return "", false
	}
	return s.Time, true
}

func (svc *Service) catchUpOnStartup(ctx context.Context) {
	select {
	case <-time.After(2 * time.Minute):
	case <-ctx.Done():
		return
	}
	if _, ok := svc.autoEnabled(ctx); !ok {
		return
	}
	if at, err := time.Parse(time.RFC3339, svc.setting(ctx, keyBackupAt)); err == nil && time.Since(at) < 24*time.Hour {
		return
	}
	svc.TriggerBackup()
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
	at, ok := svc.autoEnabled(ctx)
	if !ok || at == "" || now.Format("15:04") != at {
		return
	}
	today := now.Format("2006-01-02")
	svc.mu.Lock()
	already := svc.lastBackupDay == today
	svc.lastBackupDay = today
	svc.mu.Unlock()
	if !already {
		svc.TriggerBackup()
	}
}
