// Package apikey issues and revokes merchant API keys. The plaintext key is shown once
// at creation; only its SHA-256 hash and a display prefix are persisted.
package apikey

const (
	PrefixLive = "ml_live_"
	PrefixTest = "ml_test_"
)

// TODO(M3): create / list / revoke, last_used_at tracking.
