package database

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Activity represents an application usage activity
type Activity struct {
	ID              string     `gorm:"primaryKey;type:text" json:"id"`
	AppName         string     `gorm:"not null;type:text" json:"app_name"`
	AppBundleID     string     `gorm:"type:text" json:"app_bundle_id"`
	WindowTitle     string     `gorm:"type:text" json:"window_title"`
	Category        string     `gorm:"default:'neutral';type:text" json:"category"`
	DurationSeconds int        `gorm:"default:0" json:"duration_seconds"`
	StartedAt       time.Time  `gorm:"not null;index" json:"started_at"`
	EndedAt         *time.Time `json:"ended_at,omitempty"`
	CreatedAt       time.Time  `gorm:"autoCreateTime" json:"created_at"`
}

// BlockedSite represents a blocked domain
type BlockedSite struct {
	ID           string     `gorm:"primaryKey;type:text" json:"id"`
	Domain       string     `gorm:"unique;not null;type:text;index" json:"domain"`
	IncludeWww   bool       `gorm:"default:true" json:"include_www"`
	IsActive     bool       `gorm:"default:true" json:"is_active"`
	ScheduleType string     `gorm:"default:'always';type:text" json:"schedule_type"` // 'always', 'scheduled', 'manual'
	ScheduleData string     `gorm:"type:text" json:"schedule_data"`                  // JSON
	BypassUntil  *time.Time `json:"bypass_until,omitempty"`
	CreatedAt    time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

// PomodoroSession represents a focus session
type PomodoroSession struct {
	ID               string    `gorm:"primaryKey;type:text"`
	SessionType      string    `gorm:"default:'work';type:text"` // 'work', 'short_break', 'long_break'
	DurationMinutes  int       `gorm:"not null"`
	RemainingSeconds int       `gorm:"type:integer"`
	FocusLabel       string    `gorm:"type:text"`
	Status           string    `gorm:"default:'active';type:text;index"` // 'active', 'paused', 'completed', 'cancelled'
	StartedAt        time.Time `gorm:"not null;index"`
	PausedAt         *time.Time
	CompletedAt      *time.Time
	CreatedAt        time.Time `gorm:"autoCreateTime"`
}

// Setting represents a key-value configuration
type Setting struct {
	Key         string    `gorm:"primaryKey;type:text"`
	Value       string    `gorm:"not null;type:text"`
	Description string    `gorm:"type:text"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime"`
}

// DailyStats represents daily aggregated statistics
type DailyStats struct {
	Date                 string    `gorm:"primaryKey;type:text"` // YYYY-MM-DD
	ProductiveSeconds    int       `gorm:"default:0"`
	DistractedSeconds    int       `gorm:"default:0"`
	NeutralSeconds       int       `gorm:"default:0"`
	TotalPomodoros       int       `gorm:"default:0"`
	CompletedPomodoros   int       `gorm:"default:0"`
	TotalBlocksTriggered int       `gorm:"default:0"`
	MostUsedApp          string    `gorm:"type:text"`
	MostDistractedSite   string    `gorm:"type:text"`
	UpdatedAt            time.Time `gorm:"autoUpdateTime"`
}

// BypassLog represents a security log for bypass actions
type BypassLog struct {
	ID              string    `gorm:"primaryKey;type:text"`
	Domain          string    `gorm:"not null;type:text"`
	BypassType      string    `gorm:"not null;type:text"` // 'password', 'wait'
	DurationMinutes int       `gorm:"type:integer"`
	IPHash          string    `gorm:"type:text"`
	CreatedAt       time.Time `gorm:"autoCreateTime"`
}

// BeforeCreate hooks to generate UUIDs
func (a *Activity) BeforeCreate(tx *gorm.DB) (err error) {
	if a.ID == "" {
		a.ID = uuid.New().String()
	}
	return
}

func (b *BlockedSite) BeforeCreate(tx *gorm.DB) (err error) {
	if b.ID == "" {
		b.ID = uuid.New().String()
	}
	return
}

func (p *PomodoroSession) BeforeCreate(tx *gorm.DB) (err error) {
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	return
}

func (l *BypassLog) BeforeCreate(tx *gorm.DB) (err error) {
	if l.ID == "" {
		l.ID = uuid.New().String()
	}
	return
}
