package authapp

import "errors"

var (
	ErrInvalidOTP         = errors.New("invalid otp")
	ErrInvalidChallenge   = errors.New("invalid challenge")
	ErrInvalidInvite      = errors.New("invalid invite")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidRecovery    = errors.New("invalid recovery code")
	ErrOTPRateLimited     = errors.New("otp rate limited")
)
