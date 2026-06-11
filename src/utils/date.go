package utils

import (
	"time"
)

func StartOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func EndOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, t.Location())
}

func DaysBetween(start, end time.Time) int {
	return int(end.Sub(start).Hours() / 24)
}

func IsOverdue(deadline time.Time) bool {
	return time.Now().After(deadline)
}

func HoursOverdue(deadline time.Time) float64 {
	if !IsOverdue(deadline) {
		return 0
	}
	return time.Since(deadline).Hours()
}
