package main

import "testing"

func TestNormalizePublicBaseURL(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"plain", "https://rsnotifier.com", "https://rsnotifier.com"},
		{"trailing slash", "https://rsnotifier.com/", "https://rsnotifier.com"},
		{"whitespace and slash", "  https://rsnotifier.com///  ", "https://rsnotifier.com"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizePublicBaseURL(tc.input); got != tc.want {
				t.Fatalf("normalizePublicBaseURL(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestNormalizeVAPIDSubject(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"bare email", "milo@rsnotifier.com", "milo@rsnotifier.com"},
		{"mailto prefix", "mailto:milo@rsnotifier.com", "milo@rsnotifier.com"},
		{"https url", "https://rsnotifier.com", "https://rsnotifier.com"},
		{"empty", "", "milo@rsnotifier.com"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizeVAPIDSubject(tc.input); got != tc.want {
				t.Fatalf("normalizeVAPIDSubject(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}
