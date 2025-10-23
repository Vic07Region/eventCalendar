package storage

import "time"

func WeekDays(t time.Time) []time.Time {
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7
	}

	monday := t.AddDate(0, 0, -weekday+1)
	monday = time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, t.Location())

	days := make([]time.Time, 0, 7)
	for i := 0; i < 7; i++ {
		day := monday.AddDate(0, 0, i)
		days = append(days, day)
	}
	return days
}

func MonthDays(t time.Time) []time.Time {
	year, month, _ := t.Date()
	loc := t.Location()

	firstDay := time.Date(year, month, 1, 0, 0, 0, 0, loc)
	nextMonth := firstDay.AddDate(0, 1, 0)
	lastDay := nextMonth.AddDate(0, 0, -1)
	daysInMonth := lastDay.Day()

	days := make([]time.Time, 0, daysInMonth)
	for i := 0; i < daysInMonth; i++ {
		day := firstDay.AddDate(0, 0, i)
		days = append(days, day)
	}
	return days
}
