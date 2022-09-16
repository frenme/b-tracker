package service

import (
	"habit-tracker/internal/models"
	"habit-tracker/internal/storage"
	"strings"
	"time"
)

type HabitService struct {
	habitStorage      storage.HabitStorage
	habitEntryStorage storage.HabitEntryStorage
	statsStorage      storage.StatsStorage
}

func NewHabitService(habitStorage storage.HabitStorage, habitEntryStorage storage.HabitEntryStorage, statsStorage storage.StatsStorage) *HabitService {
	return &HabitService{
		habitStorage:      habitStorage,
		habitEntryStorage: habitEntryStorage,
		statsStorage:      statsStorage,
	}
}

func (s *HabitService) CreateHabit(name, description string) (*models.Habit, error) {
	if strings.TrimSpace(name) == "" {
		return nil, models.ErrEmptyHabitName
	}

	habit := &models.Habit{
		Name:        strings.TrimSpace(name),
		Description: strings.TrimSpace(description),
		CreatedAt:   time.Now(),
	}

	err := s.habitStorage.CreateHabit(habit)
	if err != nil {
		return nil, err
	}

	return habit, nil
}

func (s *HabitService) GetHabit(id int) (*models.Habit, error) {
	if id <= 0 {
		return nil, models.ErrInvalidHabitID
	}

	return s.habitStorage.GetHabit(id)
}

func (s *HabitService) GetAllHabits() ([]*models.Habit, error) {
	return s.habitStorage.GetAllHabits()
}

func (s *HabitService) UpdateHabit(id int, name, description string) (*models.Habit, error) {
	if id <= 0 {
		return nil, models.ErrInvalidHabitID
	}

	if strings.TrimSpace(name) == "" {
		return nil, models.ErrEmptyHabitName
	}

	habit, err := s.habitStorage.GetHabit(id)
	if err != nil {
		return nil, err
	}
	if habit == nil {
		return nil, models.ErrHabitNotFound
	}

	habit.Name = strings.TrimSpace(name)
	habit.Description = strings.TrimSpace(description)

	err = s.habitStorage.UpdateHabit(habit)
	if err != nil {
		return nil, err
	}

	return habit, nil
}

func (s *HabitService) DeleteHabit(id int) error {
	if id <= 0 {
		return models.ErrInvalidHabitID
	}

	habit, err := s.habitStorage.GetHabit(id)
	if err != nil {
		return err
	}
	if habit == nil {
		return models.ErrHabitNotFound
	}

	return s.habitStorage.DeleteHabit(id)
}