package main

import (
	"os"
	"strings"
)

// envOr returns the value of key if it is set and non-empty, otherwise fallback.
func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// defaultPublicBaseURL keeps the local test harness on localhost while
// defaulting production to the new domain.
func defaultPublicBaseURL() string {
	if isTestMode() {
		return "http://localhost:8080"
	}
	return "https://rsnotifier.com"
}

// normalizePublicBaseURL removes whitespace and trailing slashes so OAuth
// redirect URLs are always built without a double slash.
func normalizePublicBaseURL(value string) string {
	value = strings.TrimRight(strings.TrimSpace(value), "/")
	if value == "" {
		return defaultPublicBaseURL()
	}
	return value
}

// defaultListenAddr keeps the local test harness on port 8080.
func defaultListenAddr() string {
	if isTestMode() {
		return ":8080"
	}
	return ":80"
}

// normalizeVAPIDSubject accepts either a bare email address or an https URL.
// webpush-go prepends mailto: unless the value starts with https:, so a
// legacy mailto: prefix is stripped here before the value reaches the library.
func normalizeVAPIDSubject(value string) string {
	value = strings.TrimPrefix(strings.TrimSpace(value), "mailto:")
	if value == "" {
		return "milo@rsnotifier.com"
	}
	return value
}

// Deployment configuration. These values are read once at startup and may be
// overridden with environment variables so the same binary can run in the
// local test harness and in production.
var (
	// PublicBaseURL is the externally visible origin of the site. It is used
	// to build the Google OAuth redirect URL.
	PublicBaseURL = normalizePublicBaseURL(envOr("RSN_PUBLIC_BASE_URL", defaultPublicBaseURL()))

	// ListenAddr is the address the HTTP server binds to.
	ListenAddr = envOr("RSN_LISTEN", defaultListenAddr())

	// DatabasePath is the path to the SQLite database file.
	DatabasePath = envOr("RSN_DB_PATH", "feeds.db")

	// VAPIDSubject is the contact URI sent with Web Push requests. Use a bare
	// email address or an https URL; mailto: is normalized away.
	VAPIDSubject = normalizeVAPIDSubject(envOr("RSN_VAPID_SUBJECT", "milo@rsnotifier.com"))
)
