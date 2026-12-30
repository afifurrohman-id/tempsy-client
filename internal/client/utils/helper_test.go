package utils

import (
	"errors"
	"testing"
	"time"
)

func TestFormatDate(t *testing.T) {
	original := time.Local
	t.Cleanup(func() { time.Local = original })

	// The same millisecond timestamp falls on different days in these zones.
	stamp := time.Date(2024, time.March, 1, 0, 15, 42, 987000000, time.UTC).UnixMilli()
	for _, tc := range []struct {
		name   string
		offset int
		want   string
	}{
		{"UTC", 0, "2024-03-01 00:15:42"},
		{"west", -5 * 3600, "2024-02-29 19:15:42"},
		{"half-hour east", 5*3600 + 1800, "2024-03-01 05:45:42"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			time.Local = time.FixedZone(tc.name, tc.offset)
			if got := FormatDate(stamp); got != tc.want {
				t.Errorf("FormatDate(%d) = %q, want %q", stamp, got, tc.want)
			}
		})
	}
}

func TestCheckNil(t *testing.T) {
	Check(nil)
}

func TestCheckError(t *testing.T) {
	err := errors.New("sample failure")
	defer func() {
		if got := recover(); got != err.Error() {
			t.Errorf("Check panic = %v, want %q", got, err)
		}
	}()
	Check(err)
}
