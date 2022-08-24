package storage

import (
	"habit-tracker/internal/models"
	"time"
)

type HabitStorage interface {
	CreateHabit(habit *models.Habit) error
	GetHabit(id int) (*models.Habit, error)
	GetAllHabits() ([]*models.Habit, error)
	UpdateHabit(habit *models.Habit) error
	DeleteHabit(id int) error
}

type HabitEntryStorage interface {
	CreateEntry(entry *models.HabitEntry) error
	GetEntry(habitID int, date time.Time) (*models.HabitEntry, error)
	GetEntriesByHabit(habitID int) ([]*models.HabitEntry, error)
	UpdateEntry(entry *models.HabitEntry) error
	DeleteEntry(id int) error
}

type StatsStorage interface {
	GetHabitStats(habitID int) (*models.HabitStats, error)
}