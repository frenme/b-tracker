package service

import (
	"errors"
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
		return nil, errors.New("habit name cannot be empty")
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
		return nil, errors.New("invalid habit ID")
	}

	return s.habitStorage.GetHabit(id)
}

func (s *HabitService) GetAllHabits() ([]*models.Habit, error) {
	return s.habitStorage.GetAllHabits()
}

func (s *HabitService) UpdateHabit(id int, name, description string) (*models.Habit, error) {
	if id <= 0 {
		return nil, errors.New("invalid habit ID")
	}

	if strings.TrimSpace(name) == "" {
		return nil, errors.New("habit name cannot be empty")
	}

	habit, err := s.habitStorage.GetHabit(id)
	if err != nil {
		return nil, err
	}
	if habit == nil {
		return nil, errors.New("habit not found")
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
		return errors.New("invalid habit ID")
	}

	habit, err := s.habitStorage.GetHabit(id)
	if err != nil {
		return err
	}
	if habit == nil {
		return errors.New("habit not found")
	}

	return s.habitStorage.DeleteHabit(id)
}