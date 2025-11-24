package utils

import (
	"fmt"
	"time"
)

// ParseMonth parses "MMYYYY" into time.Time (first day of that month, UTC)
func ParseMonth(mmYYYY string) (time.Time, error) {
	t, err := time.ParseInLocation("012006", mmYYYY, time.UTC)
	if err != nil {
		return time.Time{}, fmt.Errorf("ParseMonth: invalid format %s, expected MMYYYY", mmYYYY)
	}
	// Ensure day 1, zero time
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), nil
}

// MonthKey formats a time as "MM/YYYY"
func MonthKey(t time.Time) string {
	return t.Format("01/2006")
}

// MonthRange returns slice of first-of-month times between start and end inclusive
func MonthRange(start, end time.Time) []time.Time {
	var out []time.Time
	for d := start; !d.After(end); d = d.AddDate(0, 1, 0) {
		out = append(out, d)
	}
	return out
}
