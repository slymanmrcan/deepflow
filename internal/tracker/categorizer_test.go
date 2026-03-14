package tracker

import "testing"

func TestCategorize_XWindowPatterns(t *testing.T) {
	tests := []string{
		"API Deposu (@apideposu) / X",
		"X'te Gündem",
		"Gundem - X",
	}

	for _, tt := range tests {
		got := Categorize("Brave Browser", tt)
		if got != "distracted" {
			t.Fatalf("expected distracted for %q, got %q", tt, got)
		}
	}
}

func TestCategorize_YouTubePattern(t *testing.T) {
	got := Categorize("Brave Browser", "LINÇ Yediğimden Haberim Yoktu! - YouTube")
	if got != "distracted" {
		t.Fatalf("expected distracted, got %q", got)
	}
}
