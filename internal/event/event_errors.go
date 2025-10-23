package event

import "errors"

var (
	ErrUserNotFound           = errors.New("user not found")
	ErrEventNotFound          = errors.New("event not found")
	ErrUserIDEmpty            = errors.New("user id is empty")
	ErrRequestUserRequired    = errors.New("user id is required")
	ErrRequestDateRequired    = errors.New("request date is required")
	ErrRequestTextRequired    = errors.New("request text is required")
	ErrRequestEventIDRequired = errors.New("request event id is required")
)
