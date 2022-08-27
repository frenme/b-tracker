package storage

import (
	"database/sql"
	"habit-tracker/internal/models"
	"time"
)

func (s *SQLiteStorage) CreateEntry(entry *models.HabitEntry) error {
	query := `INSERT OR REPLACE INTO habit_entries (habit_id, date, completed) VALUES (?, ?, ?)`
	result, err := s.db.Exec(query, entry.HabitID, entry.Date.Format("2006-01-02"), entry.Completed)
	if err != nil {
		return err
	}

	if entry.ID == 0 {
		id, err := result.LastInsertId()
		if err != nil {
			return err
		}
		entry.ID = int(id)
	}

	return nil
}

func (s *SQLiteStorage) GetEntry(habitID int, date time.Time) (*models.HabitEntry, error) {
	query := `SELECT id, habit_id, date, completed FROM habit_entries WHERE habit_id = ? AND date = ?`
	row := s.db.QueryRow(query, habitID, date.Format("2006-01-02"))

	entry := &models.HabitEntry{}
	var dateStr string
	err := row.Scan(&entry.ID, &entry.HabitID, &dateStr, &entry.Completed)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	entry.Date, err = time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, err
	}

	return entry, nil
}

func (s *SQLiteStorage) GetEntriesByHabit(habitID int) ([]*models.HabitEntry, error) {
	query := `SELECT id, habit_id, date, completed FROM habit_entries WHERE habit_id = ? ORDER BY date DESC`
	rows, err := s.db.Query(query, habitID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []*models.HabitEntry
	for rows.Next() {
		entry := &models.HabitEntry{}
		var dateStr string
		err := rows.Scan(&entry.ID, &entry.HabitID, &dateStr, &entry.Completed)
		if err != nil {
			return nil, err
		}

		entry.Date, err = time.Parse("2006-01-02", dateStr)
		if err != nil {
			return nil, err
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

func (s *SQLiteStorage) UpdateEntry(entry *models.HabitEntry) error {
	query := `UPDATE habit_entries SET completed = ? WHERE id = ?`
	_, err := s.db.Exec(query, entry.Completed, entry.ID)
	return err
}

func (s *SQLiteStorage) DeleteEntry(id int) error {
	query := `DELETE FROM habit_entries WHERE id = ?`
	_, err := s.db.Exec(query, id)
	return err
}