package storage

import (
	"habit-tracker/internal/models"
	"time"
)

func (s *SQLiteStorage) GetHabitStats(habitID int) (*models.HabitStats, error) {
	stats := &models.HabitStats{HabitID: habitID}

	totalQuery := `SELECT COUNT(*) FROM habit_entries WHERE habit_id = ?`
	completedQuery := `SELECT COUNT(*) FROM habit_entries WHERE habit_id = ? AND completed = 1`

	var total, completed int
	err := s.db.QueryRow(totalQuery, habitID).Scan(&total)
	if err != nil {
		return nil, err
	}

	err = s.db.QueryRow(completedQuery, habitID).Scan(&completed)
	if err != nil {
		return nil, err
	}

	stats.TotalCompletions = completed
	stats.TotalDays = total
	if total > 0 {
		stats.CompletionRate = float64(completed) / float64(total) * 100
	}

	currentStreak, err := s.calculateCurrentStreak(habitID)
	if err != nil {
		return nil, err
	}
	stats.CurrentStreak = currentStreak

	longestStreak, err := s.calculateLongestStreak(habitID)
	if err != nil {
		return nil, err
	}
	stats.LongestStreak = longestStreak

	return stats, nil
}

func (s *SQLiteStorage) calculateCurrentStreak(habitID int) (int, error) {
	query := `SELECT date, completed FROM habit_entries WHERE habit_id = ? AND completed = 1 ORDER BY date DESC`
	rows, err := s.db.Query(query, habitID)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	streak := 0
	today := time.Now().Format("2006-01-02")
	expectedDate := time.Now()

	for rows.Next() {
		var dateStr string
		var completed bool
		err := rows.Scan(&dateStr, &completed)
		if err != nil {
			return 0, err
		}

		if streak == 0 {
			if dateStr == today || dateStr == expectedDate.AddDate(0, 0, -1).Format("2006-01-02") {
				streak++
				date, _ := time.Parse("2006-01-02", dateStr)
				expectedDate = date.AddDate(0, 0, -1)
			} else {
				break
			}
		} else {
			if dateStr == expectedDate.Format("2006-01-02") {
				streak++
				expectedDate = expectedDate.AddDate(0, 0, -1)
			} else {
				break
			}
		}
	}

	return streak, nil
}

func (s *SQLiteStorage) calculateLongestStreak(habitID int) (int, error) {
	query := `SELECT date, completed FROM habit_entries WHERE habit_id = ? ORDER BY date ASC`
	rows, err := s.db.Query(query, habitID)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	maxStreak := 0
	currentStreak := 0
	var lastDate time.Time

	for rows.Next() {
		var dateStr string
		var completed bool
		err := rows.Scan(&dateStr, &completed)
		if err != nil {
			return 0, err
		}

		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			return 0, err
		}

		if completed {
			if lastDate.IsZero() || date.Sub(lastDate).Hours() == 24 {
				currentStreak++
			} else {
				currentStreak = 1
			}

			if currentStreak > maxStreak {
				maxStreak = currentStreak
			}
		} else {
			currentStreak = 0
		}

		lastDate = date
	}

	return maxStreak, nil
}