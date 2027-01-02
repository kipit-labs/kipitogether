package domain

import "github.com/kipit-labs/kipitid/social"

// Kinds of failure; the API answers each with its own HTTP status.
var (
	ErrNotFound  = social.ErrNotFound
	ErrConflict  = social.ErrConflict
	ErrForbidden = social.ErrForbidden
	ErrInvalid   = social.ErrInvalid
	ErrLimited   = social.ErrLimited
	// ErrUnavailable is the server too busy for it now: try again shortly.
	ErrUnavailable = social.ErrUnavailable
)

// Error is a failure the person can act on: kipitworld says it in their language, by its Code, filled in with Params.
type Error = social.Error

// Coded declares one of kind with its code.
func Coded(kind error, code, msg string) *Error { return &Error{Kind: kind, Code: code, Msg: msg} }
