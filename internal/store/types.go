package store

import "time"

type Settings struct {
	IdleMinutes    int    `json:"idleMinutes"`
	AskNoteOnClose bool   `json:"askNoteOnClose"`
	Language       string `json:"language"` // en | ru
	Theme          string `json:"theme"`    // system | light | dark
	Autostart      bool   `json:"autostart"`
	OnboardingDone bool   `json:"onboardingDone"`
}

func DefaultSettings() Settings {
	return Settings{
		IdleMinutes:    5,
		AskNoteOnClose: true,
		Language:       "ru",
		Theme:          "system",
		Autostart:      false,
		OnboardingDone: false,
	}
}

type App struct {
	ID             int64  `json:"id"`
	ExePath        string `json:"exePath"`
	DisplayName    string `json:"displayName"`
	OverlayEnabled bool   `json:"overlayEnabled"`
	Blacklisted    bool   `json:"blacklisted"`
	Hidden         bool   `json:"hidden"`
	Renamed        bool   `json:"renamed"`
	FirstSeen      string `json:"firstSeen"`
}

type HourBucket struct {
	Hour          int   `json:"hour"`
	ActiveSeconds int64 `json:"activeSeconds"`
	IdleSeconds   int64 `json:"idleSeconds"`
}

type AppDayStat struct {
	AppID         int64        `json:"appId"`
	ExePath       string       `json:"exePath"`
	DisplayName   string       `json:"displayName"`
	ActiveSeconds int64        `json:"activeSeconds"`
	IdleSeconds   int64        `json:"idleSeconds"`
	Hours         []HourBucket `json:"hours,omitempty"`
	LastNote      *Note        `json:"lastNote,omitempty"`
}

type DayStats struct {
	Day      string            `json:"day"` // YYYY-MM-DD
	Hours    []HourBucket      `json:"hours"`
	Apps     []AppDayStat      `json:"apps"`
	Segments []TimelineSegment `json:"segments,omitempty"`
}

type TimelineSegment struct {
	AppID       int64  `json:"appId"`
	ExePath     string `json:"exePath"`
	DisplayName string `json:"displayName"`
	StartUnix   int64  `json:"startUnix"`
	EndUnix     int64  `json:"endUnix"`
	ActiveSecs  int64  `json:"activeSecs,omitempty"`
	IdleSecs    int64  `json:"idleSecs,omitempty"`
}

type Session struct {
	ID        int64  `json:"id"`
	AppID     int64  `json:"appId"`
	StartedAt string `json:"startedAt"`
	EndedAt   string `json:"endedAt,omitempty"`
}

type MarkerTemplate struct {
	ID       int64  `json:"id"`
	Label    string `json:"label"`
	LabelRU  string `json:"labelRu"`
	LabelEN  string `json:"labelEn"`
	IsSystem bool   `json:"isSystem"`
	Color    string `json:"color,omitempty"`
}

type Note struct {
	ID         int64           `json:"id"`
	AppID      int64           `json:"appId"`
	SessionID  *int64          `json:"sessionId,omitempty"`
	Day        string          `json:"day"`
	TemplateID *int64          `json:"templateId,omitempty"`
	Comment    string          `json:"comment"`
	CreatedAt  string          `json:"createdAt"`
	Template   *MarkerTemplate `json:"template,omitempty"`
}

type OverlayInfo struct {
	AppID       int64    `json:"appId"`
	ExePath     string   `json:"exePath"`
	DisplayName string   `json:"displayName"`
	LastNote    *Note    `json:"lastNote,omitempty"`
	LastSession *Session `json:"lastSession,omitempty"`
	FirstShow   bool     `json:"firstShow"`
}

type NotePrompt struct {
	AppID       int64  `json:"appId"`
	ExePath     string `json:"exePath"`
	DisplayName string `json:"displayName"`
	SessionID   int64  `json:"sessionId"`
	Day         string `json:"day"`
}

type SaveNoteInput struct {
	AppID      int64  `json:"appId"`
	SessionID  *int64 `json:"sessionId,omitempty"`
	Day        string `json:"day"`
	TemplateID *int64 `json:"templateId,omitempty"`
	Comment    string `json:"comment"`
}

type UsageDelta struct {
	AppID         int64
	Day           string
	Hour          int
	ActiveSeconds int64
	IdleSeconds   int64
}

func DayString(t time.Time) string {
	return t.Format("2006-01-02")
}
