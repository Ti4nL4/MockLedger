// Package identity manages end-user accounts and browser sessions: email + password
// sign-up (Argon2id), SIWE (EIP-4361) wallet sign-in, linking a wallet to an existing
// email account, and session issuance/revocation. Only token hashes are stored.
package identity

const SessionCookieName = "ml_session"

// TODO(M3): User, Session, password hashing, SIWE login, wallet linking.
