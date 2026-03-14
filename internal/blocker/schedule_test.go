package blocker

import (
	"testing"
	"time"
)

func TestIsWithinSchedule_TodayWindow(t *testing.T) {
	now := time.Now()

	start := now.Add(-1 * time.Minute).Format("15:04")
	end := now.Add(1 * time.Minute).Format("15:04")

	sched := Schedule{
		Days:      []int{int(now.Weekday())},
		StartTime: start,
		EndTime:   end,
	}
	if !isWithinSchedule(sched) {
		t.Fatalf("expected schedule to match current time window")
	}
}

func TestIsWithinSchedule_WrongDay(t *testing.T) {
	now := time.Now()
	otherDay := (int(now.Weekday()) + 1) % 7

	sched := Schedule{
		Days:      []int{otherDay},
		StartTime: "00:00",
		EndTime:   "23:59",
	}
	if isWithinSchedule(sched) {
		t.Fatalf("expected schedule to not match on a different day")
	}
}
