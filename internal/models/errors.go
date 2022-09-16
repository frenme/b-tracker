package models

import "errors"

var (
	ErrHabitNotFound    = errors.New("habit not found")
	ErrInvalidHabitID   = errors.New("invalid habit ID")
	ErrEmptyHabitName   = errors.New("habit name cannot be empty")
	ErrInvalidDate      = errors.New("invalid date format")
	ErrEntryNotFound    = errors.New("entry not found")
)