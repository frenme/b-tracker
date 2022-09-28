package service

import (
	"habit-tracker/internal/models"
	"testing"
	"time"
)

type mockHabitStorage struct {
	habits map[int]*models.Habit
	nextID int
}

func newMockHabitStorage() *mockHabitStorage {
	return &mockHabitStorage{
		habits: make(map[int]*models.Habit),
		nextID: 1,
	}
}

func (m *mockHabitStorage) CreateHabit(habit *models.Habit) error {
	habit.ID = m.nextID
	habit.CreatedAt = time.Now()
	m.habits[habit.ID] = habit
	m.nextID++
	return nil
}

func (m *mockHabitStorage) GetHabit(id int) (*models.Habit, error) {
	habit, exists := m.habits[id]
	if !exists {
		return nil, nil
	}
	return habit, nil
}

func (m *mockHabitStorage) GetAllHabits() ([]*models.Habit, error) {
	habits := make([]*models.Habit, 0, len(m.habits))
	for _, habit := range m.habits {
		habits = append(habits, habit)
	}
	return habits, nil
}

func (m *mockHabitStorage) UpdateHabit(habit *models.Habit) error {
	m.habits[habit.ID] = habit
	return nil
}

func (m *mockHabitStorage) DeleteHabit(id int) error {
	delete(m.habits, id)
	return nil
}

type mockHabitEntryStorage struct{}

func (m *mockHabitEntryStorage) CreateEntry(entry *models.HabitEntry) error {
	return nil
}

func (m *mockHabitEntryStorage) GetEntry(habitID int, date time.Time) (*models.HabitEntry, error) {
	return nil, nil
}

func (m *mockHabitEntryStorage) GetEntriesByHabit(habitID int) ([]*models.HabitEntry, error) {
	return []*models.HabitEntry{}, nil
}

func (m *mockHabitEntryStorage) UpdateEntry(entry *models.HabitEntry) error {
	return nil
}

func (m *mockHabitEntryStorage) DeleteEntry(id int) error {
	return nil
}

type mockStatsStorage struct{}

func (m *mockStatsStorage) GetHabitStats(habitID int) (*models.HabitStats, error) {
	return &models.HabitStats{
		HabitID:          habitID,
		CurrentStreak:    0,
		LongestStreak:    0,
		TotalCompletions: 0,
		CompletionRate:   0,
	}, nil
}

func TestHabitService_CreateHabit(t *testing.T) {
	habitStorage := newMockHabitStorage()
	entryStorage := &mockHabitEntryStorage{}
	statsStorage := &mockStatsStorage{}
	
	service := NewHabitService(habitStorage, entryStorage, statsStorage)
	
	tests := []struct {
		name        string
		habitName   string
		description string
		wantErr     bool
		expectedErr error
	}{
		{
			name:        "valid habit",
			habitName:   "Exercise",
			description: "Daily exercise routine",
			wantErr:     false,
		},
		{
			name:        "empty name",
			habitName:   "",
			description: "Test description",
			wantErr:     true,
			expectedErr: models.ErrEmptyHabitName,
		},
		{
			name:        "whitespace name",
			habitName:   "   ",
			description: "Test description",
			wantErr:     true,
			expectedErr: models.ErrEmptyHabitName,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			habit, err := service.CreateHabit(tt.habitName, tt.description)
			
			if tt.wantErr {
				if err == nil {
					t.Errorf("CreateHabit() error = nil, wantErr %v", tt.wantErr)
					return
				}
				if err != tt.expectedErr {
					t.Errorf("CreateHabit() error = %v, want %v", err, tt.expectedErr)
				}
				return
			}
			
			if err != nil {
				t.Errorf("CreateHabit() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			
			if habit == nil {
				t.Error("CreateHabit() returned nil habit")
				return
			}
			
			if habit.Name != tt.habitName {
				t.Errorf("CreateHabit() habit.Name = %v, want %v", habit.Name, tt.habitName)
			}
		})
	}
}