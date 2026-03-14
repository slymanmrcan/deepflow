package handlers

import "testing"

func TestNormalizeTitleForSummary_XTitles(t *testing.T) {
	tests := []string{
		"(1) Son dakika / X - Brave Browser",
		"Gundem - X",
		"Some account on X",
		"x.com/home",
		"Twitter",
		"X'te Mehmet INCE: bir sorun var...",
		"X’te gundem",
	}

	for _, input := range tests {
		got := normalizeTitleForSummary("Brave Browser", input)
		if got != "X (Twitter)" {
			t.Fatalf("expected X (Twitter) for %q, got %q", input, got)
		}
	}
}

func TestNormalizeTitleForSummary_YouTubeTitles(t *testing.T) {
	tests := []string{
		"Best Go Tutorial - YouTube",
		"Music Mix / YouTube - Brave Browser",
		"youtube.com/watch?v=abc",
	}

	for _, input := range tests {
		got := normalizeTitleForSummary("Brave Browser", input)
		if got != "YouTube" {
			t.Fatalf("expected YouTube for %q, got %q", input, got)
		}
	}
}

func TestNormalizeTitleForSummary_ChatGPTTitles(t *testing.T) {
	tests := []string{
		"Architecture refactor plan - ChatGPT",
		"chatgpt.com/c/123",
		"(2) New chat | ChatGPT",
	}

	for _, input := range tests {
		got := normalizeTitleForSummary("Brave Browser", input)
		if got != "ChatGPT" {
			t.Fatalf("expected ChatGPT for %q, got %q", input, got)
		}
	}
}

func TestNormalizeTitleForSummary_TrimsBrowserSuffix(t *testing.T) {
	got := normalizeTitleForSummary("Brave Browser", "DeepFlow - Odaklanma Asistani - Brave Browser")
	if got != "DeepFlow - Odaklanma Asistani" {
		t.Fatalf("unexpected normalized title: %q", got)
	}
}
