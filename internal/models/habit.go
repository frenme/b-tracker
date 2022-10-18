package models

import "time"

type Habit struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type HabitEntry struct {
	ID       int       `json:"id"`
	HabitID  int       `json:"habit_id"`
	Date     time.Time `json:"date"`
	Completed bool     `json:"completed"`
}

type HabitStats struct {
	HabitID          int     `json:"habit_id"`
	CurrentStreak    int     `json:"current_streak"`
	LongestStreak    int     `json:"longest_streak"`
	TotalCompletions int     `json:"total_completions"`
	CompletionRate   float64 `json:"completion_rate"`
	TotalDays        int     `json:"total_days"`
}