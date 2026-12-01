package store

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"SpendPCTime/internal/appcanon"
	"SpendPCTime/internal/noise"

	_ "modernc.org/sqlite"
)

type SQLite struct {
	db *sql.DB
}

func OpenSQLite(path string) (*SQLite, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetConnMaxLifetime(0)
	for _, pragma := range []string{
		"PRAGMA busy_timeout=8000",
		"PRAGMA journal_mode=WAL",
		"PRAGMA synchronous=NORMAL",
		"PRAGMA foreign_keys=ON",
	} {
		if _, err := db.Exec(pragma); err != nil {
			_ = db.Close()
			return nil, err
		}
	}
	s := &SQLite{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *SQLite) Close() error {
	return s.db.Close()
}

func (s *SQLite) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS settings (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  idle_minutes INTEGER NOT NULL DEFAULT 5,
  ask_note_on_close INTEGER NOT NULL DEFAULT 1,
  language TEXT NOT NULL DEFAULT 'ru',
  theme TEXT NOT NULL DEFAULT 'system',
  autostart INTEGER NOT NULL DEFAULT 0,
  onboarding_done INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS apps (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  exe_path TEXT NOT NULL UNIQUE,
  display_name TEXT NOT NULL,
  overlay_enabled INTEGER NOT NULL DEFAULT 1,
  blacklisted INTEGER NOT NULL DEFAULT 0,
  hidden INTEGER NOT NULL DEFAULT 0,
  renamed INTEGER NOT NULL DEFAULT 0,
  canonical_key TEXT NOT NULL DEFAULT '',
  overlay_shown INTEGER NOT NULL DEFAULT 0,
  first_seen TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS usage_hourly (
  app_id INTEGER NOT NULL,
  day TEXT NOT NULL,
  hour INTEGER NOT NULL,
  active_seconds INTEGER NOT NULL DEFAULT 0,
  idle_seconds INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (app_id, day, hour),
  FOREIGN KEY (app_id) REFERENCES apps(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS sessions (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  app_id INTEGER NOT NULL,
  started_at TEXT NOT NULL,
  ended_at TEXT,
  FOREIGN KEY (app_id) REFERENCES apps(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS marker_templates (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  label TEXT NOT NULL,
  label_ru TEXT NOT NULL,
  label_en TEXT NOT NULL,
  is_system INTEGER NOT NULL DEFAULT 0,
  color TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS notes (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  app_id INTEGER NOT NULL,
  session_id INTEGER,
  day TEXT NOT NULL,
  template_id INTEGER,
  comment TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  FOREIGN KEY (app_id) REFERENCES apps(id) ON DELETE CASCADE,
  FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE SET NULL,
  FOREIGN KEY (template_id) REFERENCES marker_templates(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_usage_day ON usage_hourly(day);
CREATE INDEX IF NOT EXISTS idx_sessions_app ON sessions(app_id, started_at DESC);
CREATE INDEX IF NOT EXISTS idx_notes_app ON notes(app_id, created_at DESC);
`
	if _, err := s.db.Exec(schema); err != nil {
		return err
	}
	for _, stmt := range []string{
		`ALTER TABLE apps ADD COLUMN hidden INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE apps ADD COLUMN renamed INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE apps ADD COLUMN canonical_key TEXT NOT NULL DEFAULT ''`,
	} {
		_, _ = s.db.Exec(stmt) // ignore "duplicate column" on existing DBs
	}
	_, _ = s.db.Exec(`CREATE INDEX IF NOT EXISTS idx_apps_canonical ON apps(canonical_key)`)

	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM settings`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		def := DefaultSettings()
		_, err := s.db.Exec(`INSERT INTO settings (id, idle_minutes, ask_note_on_close, language, theme, autostart, onboarding_done)
			VALUES (1, ?, ?, ?, ?, ?, ?)`,
			def.IdleMinutes, boolInt(def.AskNoteOnClose), def.Language, def.Theme, boolInt(def.Autostart), boolInt(def.OnboardingDone))
		if err != nil {
			return err
		}
	}

	if err := s.db.QueryRow(`SELECT COUNT(*) FROM marker_templates`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		defaults := []MarkerTemplate{
			{Label: "wasted", LabelRU: "Зря", LabelEN: "Wasted", IsSystem: true, Color: "#eb5757"},
			{Label: "ok", LabelRU: "Ок", LabelEN: "OK", IsSystem: true, Color: "#6b7280"},
			{Label: "rest", LabelRU: "Отдых", LabelEN: "Rest", IsSystem: true, Color: "#2eaadc"},
			{Label: "useful", LabelRU: "Полезно", LabelEN: "Useful", IsSystem: true, Color: "#0f7b6c"},
		}
		for _, t := range defaults {
			_, err := s.db.Exec(`INSERT INTO marker_templates (label, label_ru, label_en, is_system, color) VALUES (?, ?, ?, 1, ?)`,
				t.Label, t.LabelRU, t.LabelEN, t.Color)
			if err != nil {
				return err
			}
		}
	}

	if err := s.backfillAutoHidden(); err != nil {
		return err
	}
	_ = s.pruneOldSessions()
	return nil
}

// pruneOldSessions drops closed sessions older than ~1 year to limit DB growth.
// Notes and usage_hourly are kept (history / user judgments).
func (s *SQLite) pruneOldSessions() error {
	cutoff := time.Now().AddDate(-1, 0, 0).UTC().Format(time.RFC3339)
	_, err := s.db.Exec(`DELETE FROM sessions WHERE ended_at IS NOT NULL AND ended_at < ?`, cutoff)
	if err != nil {
		return err
	}
	_, _ = s.db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`)
	return nil
}

func (s *SQLite) backfillAutoHidden() error {
	var ver int
	if err := s.db.QueryRow(`PRAGMA user_version`).Scan(&ver); err != nil {
		return err
	}
	if ver >= 5 {
		return nil
	}
	rows, err := s.db.Query(`SELECT id, exe_path, hidden FROM apps`)
	if err != nil {
		return err
	}
	defer rows.Close()
	type rowT struct {
		id     int64
		path   string
		hidden int
	}
	var list []rowT
	for rows.Next() {
		var r rowT
		if err := rows.Scan(&r.id, &r.path, &r.hidden); err != nil {
			return err
		}
		list = append(list, r)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, r := range list {
		key := appcanon.Key(r.path)
		_, _ = s.db.Exec(`UPDATE apps SET canonical_key=? WHERE id=? AND (canonical_key='' OR canonical_key IS NULL)`, key, r.id)
		if noise.HardIgnore(r.path) {
			// Drop hard-noise from tracking history so first-run lists stay clean.
			_, _ = s.db.Exec(`UPDATE apps SET hidden=1, overlay_enabled=0, blacklisted=1 WHERE id=?`, r.id)
			continue
		}
		if noise.ShouldAutoHide(r.path) {
			_, _ = s.db.Exec(`UPDATE apps SET hidden=1, overlay_enabled=0 WHERE id=?`, r.id)
		}
	}
	_, err = s.db.Exec(`PRAGMA user_version = 5`)
	return err
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func (s *SQLite) GetSettings(ctx context.Context) (Settings, error) {
	var st Settings
	var ask, auto, onboard int
	err := s.db.QueryRowContext(ctx, `SELECT idle_minutes, ask_note_on_close, language, theme, autostart, onboarding_done FROM settings WHERE id = 1`).
		Scan(&st.IdleMinutes, &ask, &st.Language, &st.Theme, &auto, &onboard)
	if err != nil {
		return Settings{}, err
	}
	st.AskNoteOnClose = ask == 1
	st.Autostart = auto == 1
	st.OnboardingDone = onboard == 1
	return st, nil
}

func (s *SQLite) SaveSettings(ctx context.Context, st Settings) error {
	_, err := s.db.ExecContext(ctx, `UPDATE settings SET idle_minutes=?, ask_note_on_close=?, language=?, theme=?, autostart=?, onboarding_done=? WHERE id=1`,
		st.IdleMinutes, boolInt(st.AskNoteOnClose), st.Language, st.Theme, boolInt(st.Autostart), boolInt(st.OnboardingDone))
	return err
}

func (s *SQLite) UpsertApp(ctx context.Context, exePath, displayName string) (App, error) {
	exePath = strings.TrimSpace(exePath)
	if exePath == "" {
		return App{}, fmt.Errorf("empty exe path")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	key := appcanon.Key(exePath)
	stem := appcanon.DisplayStem(exePath)
	if stem != "" {
		displayName = stem
	} else if displayName == "" {
		displayName = filepath.Base(exePath)
	}

	// Reuse existing app with same canonical key (game.exe / game64.exe).
	if key != "" && key != "|" {
		row := s.db.QueryRowContext(ctx, `SELECT `+appSelectCols+` FROM apps WHERE canonical_key = ? LIMIT 1`, key)
		if existing, err := scanApp(row); err == nil {
			return existing, nil
		} else if err != nil && err != sql.ErrNoRows {
			return App{}, err
		}
	}

	hidden := 0
	overlay := 1
	if noise.ShouldAutoHide(exePath) {
		hidden = 1
		overlay = 0 // noise must never spawn reminder overlays
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO apps (exe_path, display_name, first_seen, hidden, canonical_key, overlay_enabled) VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(exe_path) DO UPDATE SET
			display_name = CASE WHEN apps.renamed = 1 THEN apps.display_name ELSE excluded.display_name END,
			canonical_key = CASE WHEN apps.canonical_key = '' THEN excluded.canonical_key ELSE apps.canonical_key END`,
		exePath, displayName, now, hidden, key, overlay)
	if err != nil {
		return App{}, err
	}
	app, err := s.GetAppByPath(ctx, exePath)
	if err != nil {
		return App{}, err
	}
	return *app, nil
}

func scanApp(row interface{ Scan(dest ...any) error }) (App, error) {
	var a App
	var overlay, black, hidden, renamed int
	var first string
	if err := row.Scan(&a.ID, &a.ExePath, &a.DisplayName, &overlay, &black, &hidden, &renamed, &first); err != nil {
		return App{}, err
	}
	a.OverlayEnabled = overlay == 1
	a.Blacklisted = black == 1
	a.Hidden = hidden == 1
	a.Renamed = renamed == 1
	a.FirstSeen = first
	return a, nil
}

const appSelectCols = `id, exe_path, display_name, overlay_enabled, blacklisted, hidden, renamed, first_seen`

func (s *SQLite) GetAppByPath(ctx context.Context, exePath string) (*App, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+appSelectCols+` FROM apps WHERE exe_path = ?`, exePath)
	a, err := scanApp(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *SQLite) GetAppByID(ctx context.Context, id int64) (*App, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+appSelectCols+` FROM apps WHERE id = ?`, id)
	a, err := scanApp(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *SQLite) ListApps(ctx context.Context, opts ListAppsOpts) ([]App, error) {
	q := `SELECT ` + appSelectCols + ` FROM apps WHERE 1=1`
	if !opts.IncludeBlacklisted {
		q += ` AND blacklisted = 0`
	}
	if opts.OnlyHidden {
		q += ` AND hidden = 1`
	} else if !opts.IncludeHidden {
		q += ` AND hidden = 0`
	}
	q += ` ORDER BY display_name COLLATE NOCASE`
	rows, err := s.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []App
	for rows.Next() {
		a, err := scanApp(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *SQLite) SetHidden(ctx context.Context, appID int64, hidden bool) error {
	_, err := s.db.ExecContext(ctx, `UPDATE apps SET hidden=? WHERE id=?`, boolInt(hidden), appID)
	return err
}

func (s *SQLite) RenameApp(ctx context.Context, appID int64, displayName string) error {
	displayName = strings.TrimSpace(displayName)
	if displayName == "" {
		return fmt.Errorf("empty display name")
	}
	_, err := s.db.ExecContext(ctx, `UPDATE apps SET display_name=?, renamed=1 WHERE id=?`, displayName, appID)
	return err
}

func (s *SQLite) SetOverlayEnabled(ctx context.Context, appID int64, enabled bool) error {
	_, err := s.db.ExecContext(ctx, `UPDATE apps SET overlay_enabled=? WHERE id=?`, boolInt(enabled), appID)
	return err
}

func (s *SQLite) AddUsage(ctx context.Context, appID int64, day string, hour int, active, idle int64) error {
	return s.AddUsageBatch(ctx, []UsageDelta{{
		AppID: appID, Day: day, Hour: hour, ActiveSeconds: active, IdleSeconds: idle,
	}})
}

func (s *SQLite) AddUsageBatch(ctx context.Context, items []UsageDelta) error {
	if len(items) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO usage_hourly (app_id, day, hour, active_seconds, idle_seconds)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(app_id, day, hour) DO UPDATE SET
			active_seconds = active_seconds + excluded.active_seconds,
			idle_seconds = idle_seconds + excluded.idle_seconds`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()
	for _, it := range items {
		if _, err := stmt.ExecContext(ctx, it.AppID, it.Day, it.Hour, it.ActiveSeconds, it.IdleSeconds); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (s *SQLite) GetDayStats(ctx context.Context, day string) (DayStats, error) {
	stats := DayStats{Day: day, Hours: make([]HourBucket, 24), Apps: []AppDayStat{}}
	for i := 0; i < 24; i++ {
		stats.Hours[i] = HourBucket{Hour: i}
	}

	rows, err := s.db.QueryContext(ctx, `SELECT hour, SUM(active_seconds), SUM(idle_seconds)
		FROM usage_hourly WHERE day=? GROUP BY hour`, day)
	if err != nil {
		return stats, err
	}
	for rows.Next() {
		var h int
		var a, idle int64
		if err := rows.Scan(&h, &a, &idle); err != nil {
			rows.Close()
			return stats, err
		}
		if h >= 0 && h < 24 {
			stats.Hours[h].ActiveSeconds = a
			stats.Hours[h].IdleSeconds = idle
		}
	}
	if err := rows.Close(); err != nil {
		return stats, err
	}

	rows, err = s.db.QueryContext(ctx, `SELECT u.app_id, a.exe_path, a.display_name, SUM(u.active_seconds), SUM(u.idle_seconds)
		FROM usage_hourly u JOIN apps a ON a.id = u.app_id
		WHERE u.day=? AND a.blacklisted=0 AND a.hidden=0
		GROUP BY u.app_id
		ORDER BY SUM(u.active_seconds)+SUM(u.idle_seconds) DESC`, day)
	if err != nil {
		return stats, err
	}
	var appIDs []int64
	for rows.Next() {
		var st AppDayStat
		if err := rows.Scan(&st.AppID, &st.ExePath, &st.DisplayName, &st.ActiveSeconds, &st.IdleSeconds); err != nil {
			rows.Close()
			return stats, err
		}
		stats.Apps = append(stats.Apps, st)
		appIDs = append(appIDs, st.AppID)
	}
	if err := rows.Close(); err != nil {
		return stats, err
	}
	if err := rows.Err(); err != nil {
		return stats, err
	}

	byAppIndex := make(map[int64]int, len(stats.Apps))
	for i := range stats.Apps {
		stats.Apps[i].Hours = make([]HourBucket, 24)
		for h := 0; h < 24; h++ {
			stats.Apps[i].Hours[h] = HourBucket{Hour: h}
		}
		byAppIndex[stats.Apps[i].AppID] = i
	}
	rows, err = s.db.QueryContext(ctx, `SELECT u.app_id, u.hour, SUM(u.active_seconds), SUM(u.idle_seconds)
		FROM usage_hourly u JOIN apps a ON a.id = u.app_id
		WHERE u.day=? AND a.blacklisted=0 AND a.hidden=0
		GROUP BY u.app_id, u.hour`, day)
	if err != nil {
		return stats, err
	}
	for rows.Next() {
		var appID int64
		var hour int
		var active, idle int64
		if err := rows.Scan(&appID, &hour, &active, &idle); err != nil {
			rows.Close()
			return stats, err
		}
		idx, ok := byAppIndex[appID]
		if !ok || hour < 0 || hour >= 24 {
			continue
		}
		stats.Apps[idx].Hours[hour].ActiveSeconds = active
		stats.Apps[idx].Hours[hour].IdleSeconds = idle
	}
	if err := rows.Close(); err != nil {
		return stats, err
	}
	if err := rows.Err(); err != nil {
		return stats, err
	}

	// Timeline segments come from usage_hourly (only while the collector was running),
	// so gaps when the PC was off stay empty. Orphan open sessions must not fill the day.
	if dayStartLocal, err := time.ParseInLocation("2006-01-02", day, time.Local); err == nil {
		stats.Segments = buildUsageSegments(stats.Apps, dayStartLocal)
	}

	notes, err := s.getLastNotesForApps(ctx, appIDs)
	if err != nil {
		return stats, err
	}
	for i := range stats.Apps {
		if n, ok := notes[stats.Apps[i].AppID]; ok {
			stats.Apps[i].LastNote = n
		}
	}
	return stats, nil
}

// ListDaysWithUsage returns YYYY-MM-DD days that have any usage, ascending.
func (s *SQLite) ListDaysWithUsage(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT day FROM usage_hourly
		WHERE active_seconds + idle_seconds > 0
		ORDER BY day`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var day string
		if err := rows.Scan(&day); err != nil {
			return nil, err
		}
		out = append(out, day)
	}
	return out, rows.Err()
}

func (s *SQLite) getLastNotesForApps(ctx context.Context, appIDs []int64) (map[int64]*Note, error) {
	out := map[int64]*Note{}
	if len(appIDs) == 0 {
		return out, nil
	}

	// Load templates first — never nest queries while another result set is open
	// (MaxOpenConns=1 would deadlock).
	temps, err := s.ListTemplates(ctx)
	if err != nil {
		return out, err
	}
	tempByID := map[int64]MarkerTemplate{}
	for _, t := range temps {
		tempByID[t.ID] = t
	}

	wanted := map[int64]struct{}{}
	for _, id := range appIDs {
		wanted[id] = struct{}{}
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT n.id, n.app_id, n.session_id, n.day, n.template_id, n.comment, n.created_at
		FROM notes n
		INNER JOIN (
			SELECT app_id, MAX(created_at) AS max_created
			FROM notes
			GROUP BY app_id
		) latest ON latest.app_id = n.app_id AND latest.max_created = n.created_at`)
	if err != nil {
		return out, err
	}
	defer rows.Close()

	for rows.Next() {
		var n Note
		var sessID, tmplID sql.NullInt64
		if err := rows.Scan(&n.ID, &n.AppID, &sessID, &n.Day, &tmplID, &n.Comment, &n.CreatedAt); err != nil {
			return out, err
		}
		if _, ok := wanted[n.AppID]; !ok {
			continue
		}
		if sessID.Valid {
			v := sessID.Int64
			n.SessionID = &v
		}
		if tmplID.Valid {
			v := tmplID.Int64
			n.TemplateID = &v
			if t, ok := tempByID[v]; ok {
				tt := t
				n.Template = &tt
			}
		}
		nn := n
		out[n.AppID] = &nn
	}
	return out, rows.Err()
}

// buildUsageSegments merges consecutive hours with recorded usage into timeline blocks.
// The last hour of a run is trimmed to the actual recorded minutes (capped at 60).
func buildUsageSegments(apps []AppDayStat, dayStartLocal time.Time) []TimelineSegment {
	var out []TimelineSegment
	for _, app := range apps {
		if len(app.Hours) < 24 {
			continue
		}
		h := 0
		for h < 24 {
			total := app.Hours[h].ActiveSeconds + app.Hours[h].IdleSeconds
			if total <= 0 {
				h++
				continue
			}
			startH := h
			var activeSum, idleSum int64
			for h < 24 {
				t := app.Hours[h].ActiveSeconds + app.Hours[h].IdleSeconds
				if t <= 0 {
					break
				}
				activeSum += app.Hours[h].ActiveSeconds
				idleSum += app.Hours[h].IdleSeconds
				h++
			}
			endH := h - 1
			lastTotal := app.Hours[endH].ActiveSeconds + app.Hours[endH].IdleSeconds
			lastMins := float64(lastTotal) / 60.0
			if lastMins > 60 {
				lastMins = 60
			}
			if lastMins < 1 && lastTotal > 0 {
				lastMins = 1
			}
			start := dayStartLocal.Add(time.Duration(startH) * time.Hour)
			end := dayStartLocal.Add(time.Duration(endH)*time.Hour + time.Duration(lastMins*float64(time.Minute)))
			if !end.After(start) {
				continue
			}
			out = append(out, TimelineSegment{
				AppID:       app.AppID,
				ExePath:     app.ExePath,
				DisplayName: app.DisplayName,
				StartUnix:   start.Unix(),
				EndUnix:     end.Unix(),
				ActiveSecs:  activeSum,
				IdleSecs:    idleSum,
			})
		}
	}
	return out
}

// CloseOrphanedSessions ends open sessions using the last recorded usage hour (or started_at).
// Call on app start so a reboot does not leave sessions spanning the offline gap.
func (s *SQLite) CloseOrphanedSessions(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `SELECT id, app_id, started_at FROM sessions WHERE ended_at IS NULL`)
	if err != nil {
		return err
	}
	type openSess struct {
		id, appID int64
		started   string
	}
	var list []openSess
	for rows.Next() {
		var o openSess
		if err := rows.Scan(&o.id, &o.appID, &o.started); err != nil {
			rows.Close()
			return err
		}
		list = append(list, o)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, o := range list {
		endedAt := o.started
		startedUTC, errStart := time.Parse(time.RFC3339, o.started)
		var day string
		var hour int
		err := s.db.QueryRowContext(ctx, `
			SELECT day, hour FROM usage_hourly
			WHERE app_id=?
			ORDER BY day DESC, hour DESC LIMIT 1`, o.appID).Scan(&day, &hour)
		if err == nil && day != "" {
			if t, parseErr := time.ParseInLocation("2006-01-02", day, time.Local); parseErr == nil {
				candidate := t.Add(time.Duration(hour+1) * time.Hour).UTC()
				if errStart == nil && !candidate.Before(startedUTC) {
					endedAt = candidate.Format(time.RFC3339)
				}
			}
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE sessions SET ended_at=? WHERE id=? AND ended_at IS NULL`, endedAt, o.id); err != nil {
			return err
		}
	}
	return nil
}

func (s *SQLite) OpenSession(ctx context.Context, appID int64, startedAt string) (Session, error) {
	res, err := s.db.ExecContext(ctx, `INSERT INTO sessions (app_id, started_at) VALUES (?, ?)`, appID, startedAt)
	if err != nil {
		return Session{}, err
	}
	id, _ := res.LastInsertId()
	return Session{ID: id, AppID: appID, StartedAt: startedAt}, nil
}

func (s *SQLite) CloseSession(ctx context.Context, sessionID int64, endedAt string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE sessions SET ended_at=? WHERE id=? AND ended_at IS NULL`, endedAt, sessionID)
	return err
}

func (s *SQLite) GetOpenSessionByApp(ctx context.Context, appID int64) (*Session, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, app_id, started_at, COALESCE(ended_at,'') FROM sessions WHERE app_id=? AND ended_at IS NULL ORDER BY id DESC LIMIT 1`, appID)
	var sess Session
	var ended string
	if err := row.Scan(&sess.ID, &sess.AppID, &sess.StartedAt, &ended); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	if ended != "" {
		sess.EndedAt = ended
	}
	return &sess, nil
}

func (s *SQLite) GetLastSession(ctx context.Context, appID int64) (*Session, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, app_id, started_at, COALESCE(ended_at,'') FROM sessions WHERE app_id=? ORDER BY started_at DESC LIMIT 1`, appID)
	var sess Session
	var ended string
	if err := row.Scan(&sess.ID, &sess.AppID, &sess.StartedAt, &ended); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	sess.EndedAt = ended
	return &sess, nil
}

func (s *SQLite) ListTemplates(ctx context.Context) ([]MarkerTemplate, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, label, label_ru, label_en, is_system, color FROM marker_templates ORDER BY is_system DESC, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MarkerTemplate
	for rows.Next() {
		var t MarkerTemplate
		var sys int
		if err := rows.Scan(&t.ID, &t.Label, &t.LabelRU, &t.LabelEN, &sys, &t.Color); err != nil {
			return nil, err
		}
		t.IsSystem = sys == 1
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *SQLite) CreateTemplate(ctx context.Context, label, labelRU, labelEN, color string) (MarkerTemplate, error) {
	if labelRU == "" {
		labelRU = label
	}
	if labelEN == "" {
		labelEN = label
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO marker_templates (label, label_ru, label_en, is_system, color) VALUES (?, ?, ?, 0, ?)`,
		label, labelRU, labelEN, color)
	if err != nil {
		return MarkerTemplate{}, err
	}
	id, _ := res.LastInsertId()
	return MarkerTemplate{ID: id, Label: label, LabelRU: labelRU, LabelEN: labelEN, Color: color}, nil
}

func (s *SQLite) DeleteTemplate(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM marker_templates WHERE id=? AND is_system=0`, id)
	return err
}

func (s *SQLite) SaveNote(ctx context.Context, in SaveNoteInput) (Note, error) {
	if in.Day == "" {
		in.Day = DayString(time.Now())
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx, `INSERT INTO notes (app_id, session_id, day, template_id, comment, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		in.AppID, in.SessionID, in.Day, in.TemplateID, in.Comment, now)
	if err != nil {
		return Note{}, err
	}
	id, _ := res.LastInsertId()
	note := Note{ID: id, AppID: in.AppID, SessionID: in.SessionID, Day: in.Day, TemplateID: in.TemplateID, Comment: in.Comment, CreatedAt: now}
	if in.TemplateID != nil {
		temps, _ := s.ListTemplates(ctx)
		for i := range temps {
			if temps[i].ID == *in.TemplateID {
				t := temps[i]
				note.Template = &t
				break
			}
		}
	}
	return note, nil
}

func (s *SQLite) GetLastNote(ctx context.Context, appID int64) (*Note, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, app_id, session_id, day, template_id, comment, created_at FROM notes WHERE app_id=? ORDER BY created_at DESC LIMIT 1`, appID)
	var n Note
	var sessID, tmplID sql.NullInt64
	if err := row.Scan(&n.ID, &n.AppID, &sessID, &n.Day, &tmplID, &n.Comment, &n.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	if sessID.Valid {
		v := sessID.Int64
		n.SessionID = &v
	}
	if tmplID.Valid {
		v := tmplID.Int64
		n.TemplateID = &v
		temps, _ := s.ListTemplates(ctx)
		for i := range temps {
			if temps[i].ID == v {
				t := temps[i]
				n.Template = &t
				break
			}
		}
	}
	return &n, nil
}

func (s *SQLite) ListNotes(ctx context.Context, appID int64, limit int) ([]Note, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, app_id, session_id, day, template_id, comment, created_at FROM notes WHERE app_id=? ORDER BY created_at DESC LIMIT ?`, appID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	temps, _ := s.ListTemplates(ctx)
	byID := map[int64]MarkerTemplate{}
	for _, t := range temps {
		byID[t.ID] = t
	}
	var out []Note
	for rows.Next() {
		var n Note
		var sessID, tmplID sql.NullInt64
		if err := rows.Scan(&n.ID, &n.AppID, &sessID, &n.Day, &tmplID, &n.Comment, &n.CreatedAt); err != nil {
			return nil, err
		}
		if sessID.Valid {
			v := sessID.Int64
			n.SessionID = &v
		}
		if tmplID.Valid {
			v := tmplID.Int64
			n.TemplateID = &v
			if t, ok := byID[v]; ok {
				tt := t
				n.Template = &tt
			}
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
