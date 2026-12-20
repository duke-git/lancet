package datetime

import (
	"testing"
	"time"
	_ "time/tzdata"
)

func TestBeginOfDaySkippedMidnight(t *testing.T) {
	for _, tc := range []struct {
		zone              string
		year              int
		month             time.Month
		day, hour, minute int
	}{
		{"America/Sao_Paulo", 2018, time.November, 4, 1, 0},
		{"Asia/Kathmandu", 1986, time.January, 1, 0, 15},
		{"America/Sao_Paulo", 2018, time.November, 5, 0, 0},
	} {
		loc, err := time.LoadLocation(tc.zone)
		if err != nil {
			t.Fatal(err)
		}
		noon := time.Date(tc.year, tc.month, tc.day, 12, 0, 0, 0, loc)
		want := time.Date(tc.year, tc.month, tc.day, tc.hour, tc.minute, 0, 0, loc)
		if got := BeginOfDay(noon); got != want {
			t.Errorf("BeginOfDay(%v) = %v, want %v", noon, got, want)
		}
	}
}

func TestBeginOfDayRepeatedMidnight(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Amman")
	if err != nil {
		t.Fatal(err)
	}

	// Local midnight on October 30 occurred at 21:00 and 22:00 UTC on October 29.
	want := time.Date(2020, time.October, 29, 21, 0, 0, 0, time.UTC)
	for _, input := range []time.Time{
		want,
		want.Add(30 * time.Minute),
		want.Add(time.Hour),
		want.Add(90 * time.Minute),
		time.Date(2020, time.October, 30, 12, 0, 0, 0, loc),
	} {
		input = input.In(loc)
		if got := BeginOfDay(input); !got.Equal(want) {
			t.Errorf("BeginOfDay(%v) = %v, want %v", input, got, want.In(loc))
		}
	}
}
