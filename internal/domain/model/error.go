package model

import "errors"

var (
	ErrUserNotFound = errors.New("NOT_FOUND")
	ErrScheduleNotFound = errors.New("SCHEDULE_NOT_FOUND")
	ErrCaptcha      = errors.New("CAPTCHA_REQUIRED")
)
