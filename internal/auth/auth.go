// Package auth provides request authentication and authorization: merchant API keys
// for the REST API, session cookies for the web portal, SIWE (EIP-4361) verification
// with atomic single-use nonces, and RBAC. Actor identity always comes from the
// authentication context, never from request bodies.
package auth

type Role string

const (
	RoleUser        Role = "user"
	RoleOpsOperator Role = "ops_operator"
	RoleOpsApprover Role = "ops_approver"
)
