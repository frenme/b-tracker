package storage

import (
	"database/sql"
	"habit-tracker/internal/models"
)

func (s *SQLiteStorage) CreateHabit(habit *models.Habit) error {
	query := `INSERT INTO habits (name, description) VALUES (?, ?)`
	result, err := s.db.Exec(query, habit.Name, habit.Description)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	habit.ID = int(id)
	return nil
}

func (s *SQLiteStorage) GetHabit(id int) (*models.Habit, error) {
	query := `SELECT id, name, description, created_at FROM habits WHERE id = ?`
	row := s.db.QueryRow(query, id)

	habit := &models.Habit{}
	err := row.Scan(&habit.ID, &habit.Name, &habit.Description, &habit.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return habit, nil
}

func (s *SQLiteStorage) GetAllHabits() ([]*models.Habit, error) {
	query := `SELECT id, name, description, created_at FROM habits ORDER BY created_at DESC`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var habits []*models.Habit
	for rows.Next() {
		habit := &models.Habit{}
		err := rows.Scan(&habit.ID, &habit.Name, &habit.Description, &habit.CreatedAt)
		if err != nil {
			return nil, err
		}
		habits = append(habits, habit)
	}

	return habits, nil
}

func (s *SQLiteStorage) UpdateHabit(habit *models.Habit) error {
	query := `UPDATE habits SET name = ?, description = ? WHERE id = ?`
	_, err := s.db.Exec(query, habit.Name, habit.Description, habit.ID)
	return err
}

func (s *SQLiteStorage) DeleteHabit(id int) error {
	query := `DELETE FROM habits WHERE id = ?`
	_, err := s.db.Exec(query, id)
	return err
}