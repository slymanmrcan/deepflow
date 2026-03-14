package blocker

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/user/deepflow/internal/database"
	"github.com/user/deepflow/internal/platform"
	"github.com/user/deepflow/internal/pomodoro"
	"gorm.io/gorm"
)

// Schedule defines the structure for time-based blocking
type Schedule struct {
	Days      []int  `json:"days"`       // 0=Sunday, 1=Monday, ...
	StartTime string `json:"start_time"` // HH:MM (24h)
	EndTime   string `json:"end_time"`   // HH:MM (24h)
}

// Service handles the core logic for blocking
type Service struct {
	DB   *gorm.DB
	pomo *pomodoro.Service
}

func NewService(db *gorm.DB) *Service {
	return &Service{DB: db}
}

func (s *Service) SetPomodoroService(p *pomodoro.Service) {
	s.pomo = p
}

// StartScheduler starts the periodic check
func (s *Service) StartScheduler() {
	ticker := time.NewTicker(30 * time.Second)
	go func() {
		for range ticker.C {
			if err := s.SyncHosts(); err != nil {
				if errors.Is(err, ErrHostsPermissionDenied) {
					continue
				}
				log.Printf("Error syncing hosts: %v", err)
			}
		}
	}()
}

// SyncHosts calculates which sites should be blocked and updates /etc/hosts
func (s *Service) SyncHosts() error {
	if !platform.IsElevated() {
		return ErrHostsPermissionDenied
	}

	var sites []database.BlockedSite
	if err := s.DB.Find(&sites).Error; err != nil {
		return err
	}

	// Check Pomodoro state
	isWorkMode := false
	if s.pomo != nil {
		status := s.pomo.GetStatus()
		if status.State == pomodoro.StateWork {
			isWorkMode = true
		}
	}

	var domainsToBlock []string
	for _, site := range sites {
		if s.shouldBlock(&site, isWorkMode) {
			domainsToBlock = append(domainsToBlock, site.Domain)
		}
	}

	return UpdateBlockedHosts(domainsToBlock)
}

// shouldBlock determines if a site should be blocked right now
func (s *Service) shouldBlock(site *database.BlockedSite, isWorkMode bool) bool {
	if !site.IsActive {
		return false
	}

	// Always block if in Pomodoro Work Mode
	if isWorkMode {
		log.Printf("[Blocker] Blocking %s due to Pomodoro Work Mode", site.Domain)
		return true
	}

	// Check Bypass
	if site.BypassUntil != nil && site.BypassUntil.After(time.Now()) {
		return false
	}

	// Check Schedule
	if site.ScheduleType == "scheduled" && site.ScheduleData != "" {
		var schedule Schedule
		if err := json.Unmarshal([]byte(site.ScheduleData), &schedule); err == nil {
			return isWithinSchedule(schedule)
		} else {
			log.Printf("Error parsing schedule for %s: %v", site.Domain, err)
			// If schedule is invalid but active, maybe default to block?
			// Or safe fail to not block. Let's safe fail to not block if schedule is corrupt.
			return false
		}
	}

	// Default: "always" or unknown type (treated as always if active)
	return true
}

func isWithinSchedule(sched Schedule) bool {
	now := time.Now()

	// Check Day
	today := int(now.Weekday())
	dayMatch := false
	for _, d := range sched.Days {
		if d == today {
			dayMatch = true
			break
		}
	}
	if !dayMatch {
		return false
	}

	// Check Time
	current := now.Hour()*60 + now.Minute()

	var startH, startM int
	fmt.Sscanf(sched.StartTime, "%d:%d", &startH, &startM)
	start := startH*60 + startM

	var endH, endM int
	fmt.Sscanf(sched.EndTime, "%d:%d", &endH, &endM)
	end := endH*60 + endM

	if start <= end {
		return current >= start && current < end
	} else {
		// Cross-midnight (e.g. 23:00 to 02:00)
		return current >= start || current < end
	}
}
