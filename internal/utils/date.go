package utils

import (
	"time"
)

func ParseDateString(dateStr string) (time.Time, error) {
	if dateStr == "" {
		return time.Now(), nil
	}
	
	return time.Parse("2006-01-02", dateStr)
}

func NormalizeDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func FormatDate(t time.Time) string {
	return t.Format("2006-01-02")
}

func IsToday(t time.Time) bool {
	now := time.Now()
	return t.Year() == now.Year() && t.Month() == now.Month() && t.Day() == now.Day()
}