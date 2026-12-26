package shared

import "errors"

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")
var ErrForbidden = errors.New("forbidden")
var ErrUnauthenticated = errors.New("unauthenticated")
var ErrStepUpRequired = errors.New("step up required")
var ErrRateLimited = errors.New("rate limited")

type ValidationError struct {
	Field string
	Rule  string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Rule
}
