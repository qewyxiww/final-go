package api

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

func afterNow(date, now time.Time) bool {
	d := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	n := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return d.After(n)
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("repeat is empty")
	}

	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("invalid date: %w", err)
	}

	parts := strings.Fields(repeat)

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", fmt.Errorf("invalid repeat rule: %q", repeat)
		}
		interval, err := strconv.Atoi(parts[1])
		if err != nil || interval < 1 || interval > 400 {
			return "", fmt.Errorf("invalid interval: %q", parts[1])
		}
		for {
			date = date.AddDate(0, 0, interval)
			if afterNow(date, now) {
				break
			}
		}

	case "y":
		if len(parts) != 1 {
			return "", fmt.Errorf("invalid repeat rule: %q", repeat)
		}
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}

	case "w":
		if len(parts) != 2 {
			return "", fmt.Errorf("invalid repeat rule: %q", repeat)
		}
		weekdays, err := parseWeekdays(parts[1])
		if err != nil {
			return "", err
		}
		for {
			date = date.AddDate(0, 0, 1)
			if containsInt(weekdays, int(date.Weekday())) && afterNow(date, now) {
				break
			}
		}

	case "m":
		if len(parts) < 2 {
			return "", fmt.Errorf("invalid repeat rule: %q", repeat)
		}
		days, err := parseMonthDays(parts[1])
		if err != nil {
			return "", err
		}
		var months []int
		if len(parts) >= 3 {
			months, err = parseMonths(parts[2])
			if err != nil {
				return "", err
			}
		}
		date = nextMonthDate(date, now, days, months)

	default:
		return "", fmt.Errorf("unknown repeat rule: %q", parts[0])
	}

	return date.Format(DateFormat), nil
}

func nextMonthDate(date, now time.Time, days, months []int) time.Time {
	for {
		date = date.AddDate(0, 0, 1)
		if !afterNow(date, now) {
			continue
		}
		if len(months) > 0 && !containsInt(months, int(date.Month())) {
			continue
		}
		lastDay := lastDayOfMonth(date)
		for _, d := range days {
			actual := d
			if d < 0 {
				actual = lastDay + d + 1
			}
			if actual == date.Day() {
				return date
			}
		}
	}
}

func parseWeekdays(s string) ([]int, error) {
	parts := strings.Split(s, ",")
	result := make([]int, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || n < 1 || n > 7 {
			return nil, fmt.Errorf("invalid weekday: %q", p)
		}
		result = append(result, n%7)
	}
	return result, nil
}

func parseMonthDays(s string) ([]int, error) {
	parts := strings.Split(s, ",")
	result := make([]int, 0, len(parts))
	seen := map[int]bool{}
	for _, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || n == 0 || n < -2 || n > 31 {
			return nil, fmt.Errorf("invalid month day: %q", p)
		}
		if seen[n] {
			return nil, fmt.Errorf("duplicate month day: %d", n)
		}
		seen[n] = true
		result = append(result, n)
	}
	return result, nil
}

func parseMonths(s string) ([]int, error) {
	parts := strings.Split(s, ",")
	result := make([]int, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || n < 1 || n > 12 {
			return nil, fmt.Errorf("invalid month: %q", p)
		}
		result = append(result, n)
	}
	return result, nil
}

func lastDayOfMonth(t time.Time) int {
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func containsInt(slice []int, val int) bool {
	for _, v := range slice {
		if v == val {
			return true
		}
	}
	return false
}
