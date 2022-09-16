package service

import (
	"habit-tracker/internal/models"
	"time"
)

func (s *HabitService) CheckInHabit(habitID int, date time.Time, completed bool) (*models.HabitEntry, error) {
	if habitID <= 0 {
		return nil, models.ErrInvalidHabitID
	}

	habit, err := s.habitStorage.GetHabit(habitID)
	if err != nil {
		return nil, err
	}
	if habit == nil {
		return nil, models.ErrHabitNotFound
	}

	dateOnly := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)

	existingEntry, err := s.habitEntryStorage.GetEntry(habitID, dateOnly)
	if err != nil {
		return nil, err
	}

	var entry *models.HabitEntry
	if existingEntry != nil {
		existingEntry.Completed = completed
		err = s.habitEntryStorage.UpdateEntry(existingEntry)
		if err != nil {
			return nil, err
		}
		entry = existingEntry
	} else {
		entry = &models.HabitEntry{
			HabitID:   habitID,
			Date:      dateOnly,
			Completed: completed,
		}
		err = s.habitEntryStorage.CreateEntry(entry)
		if err != nil {
			return nil, err
		}
	}

	return entry, nil
}

func (s *HabitService) GetHabitEntries(habitID int) ([]*models.HabitEntry, error) {
	if habitID <= 0 {
		return nil, models.ErrInvalidHabitID
	}

	habit, err := s.habitStorage.GetHabit(habitID)
	if err != nil {
		return nil, err
	}
	if habit == nil {
		return nil, models.ErrHabitNotFound
	}

	return s.habitEntryStorage.GetEntriesByHabit(habitID)
}

func (s *HabitService) GetHabitStats(habitID int) (*models.HabitStats, error) {
	if habitID <= 0 {
		return nil, models.ErrInvalidHabitID
	}

	habit, err := s.habitStorage.GetHabit(habitID)
	if err != nil {
		return nil, err
	}
	if habit == nil {
		return nil, models.ErrHabitNotFound
	}

	return s.statsStorage.GetHabitStats(habitID)
}