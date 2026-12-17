package datetime

import (
	"testing"
	"time"
)

func FuzzHourBoundaries(f *testing.F) {
	// Exercise both sides of full-hour and half-hour clock changes.
	var transitions []time.Time
	for _, tc := range []struct{ zone, utc string }{
		{"America/New_York", "2024-03-10T07:00:00Z"},
		{"America/New_York", "2024-11-03T06:00:00Z"},
		{"Australia/Lord_Howe", "2024-04-06T15:00:00Z"},
		{"Australia/Lord_Howe", "2024-10-05T15:30:00Z"},
	} {
		loc, err := time.LoadLocation(tc.zone)
		if err != nil {
			f.Fatal(err)
		}
		at, err := time.Parse(time.RFC3339, tc.utc)
		if err != nil {
			f.Fatal(err)
		}
		for _, delta := range []int64{-1, 0, 1, int64(15 * time.Minute)} {
			f.Add(uint8(len(transitions)), delta)
		}
		transitions = append(transitions, at.In(loc))
	}

	f.Fuzz(func(t *testing.T, index uint8, nanos int64) {
		at := transitions[int(index)%len(transitions)].Add(time.Duration(nanos) % (2 * time.Hour))
		start, end := BeginOfHour(at), EndOfHour(at)
		if start.After(at) || end.Before(at) {
			t.Fatalf("%v outside [%v, %v]", at, start, end)
		}

		// The offset distinguishes the two occurrences of a repeated hour.
		sameHour := func(other time.Time) bool {
			_, offset := at.Zone()
			_, otherOffset := other.Zone()
			return offset == otherOffset && at.Year() == other.Year() &&
				at.YearDay() == other.YearDay() && at.Hour() == other.Hour()
		}
		if !sameHour(start) || !sameHour(end) ||
			sameHour(start.Add(-time.Nanosecond)) || sameHour(end.Add(time.Nanosecond)) {
			t.Fatalf("wrong hour boundaries for %v: [%v, %v]", at, start, end)
		}
	})
}
