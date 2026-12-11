// Package destination manages merchant payout destinations. Adding an address requires
// a signed ownership message from that address; payouts to it are refused until
// unlocked_at (created_at + UnlockDelay) to limit account-takeover damage.
package destination

import "time"

const UnlockDelay = 24 * time.Hour

// TODO(M3): add / label / set default / delete, ownership challenge + signature check.
