// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package api

import (
	"net/http"
	stdsync "sync"

	"github.com/Yescrypt/ToolBook/internal/security"
	"github.com/Yescrypt/ToolBook/internal/store"
	"github.com/Yescrypt/ToolBook/internal/sync"
	"github.com/Yescrypt/ToolBook/internal/update"
)

// Deps is the shared dependency set every handler group needs. Handlers
// are methods on *Deps so they can all share one struct without a big
// constructor; each handler group (tools, commands/search,
// favorites/history) registers its own routes via its own
// Register*Routes(mux, deps) function — see internal/server/routes.go for
// the call sites.
type Deps struct {
	bookOptimizer  stdsync.Mutex
	communityBooks communityCache
	Store          *store.Store
	// DataDir is the resolved data directory (file-target uploads live under targets/).
	DataDir string
	// Sync runs GitHub sync in the background (nil only in tests that don't
	// exercise /sync or /settings/sync).
	Sync *sync.Service
	// Update checks for new releases (nil disables /update).
	Update *update.Service
	// Security lists built-in components and checks them (nil disables /security).
	Security *security.Service
	// IconClient fetches user-supplied icon URLs; nil means the locked-down
	// default (tests inject their own).
	IconClient *http.Client
	// OnUpdated runs after an update was applied and its response was sent;
	// the app uses it to restart itself on the new binary (nil: manual restart).
	OnUpdated func()
}
