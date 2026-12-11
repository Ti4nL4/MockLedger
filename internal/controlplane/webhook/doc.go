// Package webhook manages merchant webhook endpoints: URL, HMAC-SHA256 signing secret
// rotation, delivery history read from outbox_events, and manual retry. Actual delivery
// is performed by internal/notification.
package webhook
