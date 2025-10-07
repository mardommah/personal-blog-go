package utils

import (
	"fmt"
	"time"
)

func ParseTimeString(s string) (time.Time, error) {
	// beberapa layout untuk menangani varian (dengan/ tanpa millisecond, RFC3339, dll.)
	layouts := []string{
		"2006-01-02 15:04:05.000",    // contoh: 2025-10-04 21:08:16.000
		"2006-01-02 15:04:05.000000", // microseconds
		"2006-01-02 15:04:05",        // tanpa fractional
		time.RFC3339,                 // e.g. 2025-10-04T21:08:16Z
	}

	for _, l := range layouts {
		if t, err := time.ParseInLocation(l, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized time format: %s", s)
}
