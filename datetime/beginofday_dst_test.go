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
