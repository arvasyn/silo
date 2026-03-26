package timeutil

import "time"

func NullableTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}

	return &t
}
