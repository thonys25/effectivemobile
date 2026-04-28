package utils

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

func ParseMonthYear(customDate string) (time.Time, error) {
	parts := strings.Split(customDate, "-")
	if len(parts) != 2 {
		return time.Time{}, errors.New("invalid format")
	}

	month, err := strconv.Atoi(parts[0])
	if err != nil || month < 1 || month > 12 {
		return time.Time{}, errors.New("invalid month")
	}

	year, err := strconv.Atoi(parts[1])
	if err != nil {
		return time.Time{}, errors.New("invalid year")
	}

	return time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC), nil
}
