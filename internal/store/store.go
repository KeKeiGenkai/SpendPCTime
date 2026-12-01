package store

import "context"

// Store is the persistence boundary. Swap implementations later for sync/cloud.
type Store interface {
	Close() error

	GetSettings(ctx context.Context) (Settings, error)
	SaveSettings(ctx context.Context, s Settings) error

	UpsertApp(ctx context.Context, exePath, displayName string) (App, error)
	GetAppByPath(ctx context.Context, exePath string) (*App, error)
	GetAppByID(ctx context.Context, id int64) (*App, error)
	ListApps(ctx context.Context, opts ListAppsOpts) ([]App, error)
	SetHidden(ctx context.Context, appID int64, hidden bool) error
	RenameApp(ctx context.Context, appID int64, displayName string) error
	SetOverlayEnabled(ctx context.Context, appID int64, enabled bool) error

	AddUsage(ctx context.Context, appID int64, day string, hour int, active, idle int64) error
	AddUsageBatch(ctx context.Context, items []UsageDelta) error
	GetDayStats(ctx context.Context, day string) (DayStats, error)
	ListDaysWithUsage(ctx context.Context) ([]string, error)

	OpenSession(ctx context.Context, appID int64, startedAt string) (Session, error)
	CloseSession(ctx context.Context, sessionID int64, endedAt string) error
	CloseOrphanedSessions(ctx context.Context) error
	GetOpenSessionByApp(ctx context.Context, appID int64) (*Session, error)
	GetLastSession(ctx context.Context, appID int64) (*Session, error)

	ListTemplates(ctx context.Context) ([]MarkerTemplate, error)
	CreateTemplate(ctx context.Context, label, labelRU, labelEN, color string) (MarkerTemplate, error)
	DeleteTemplate(ctx context.Context, id int64) error

	SaveNote(ctx context.Context, in SaveNoteInput) (Note, error)
	GetLastNote(ctx context.Context, appID int64) (*Note, error)
	ListNotes(ctx context.Context, appID int64, limit int) ([]Note, error)
}

// ListAppsOpts controls which apps are returned.
type ListAppsOpts struct {
	IncludeBlacklisted bool
	OnlyHidden         bool // only hidden apps
	IncludeHidden      bool // include both visible and hidden (ignored if OnlyHidden)
}
