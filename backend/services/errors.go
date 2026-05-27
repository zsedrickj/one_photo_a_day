package services

import "errors"

var (
	ErrNotFound       = errors.New("not found")
	ErrConflict       = errors.New("conflict")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrDailyLimit     = errors.New("daily limit")
	ErrMaxPosts       = errors.New("max posts")
	ErrSelfReact      = errors.New("self react")
	ErrInvalidInput   = errors.New("invalid input")
	ErrCannotUnfollow = errors.New("cannot unfollow self")
)
