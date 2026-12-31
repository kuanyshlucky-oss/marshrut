package httpapi

import (
	"testing"
	"time"
)

func TestRoadmapYear(t *testing.T) {
	cases := []struct {
		date string
		want int
	}{
		{"2026-06-15", 2026},
		{"2026-12-11", 2026},
		{"2026-12-12", 2027},
		{"2026-12-31", 2027},
		{"2027-01-01", 2027},
	}
	for _, c := range cases {
		d, err := time.Parse("2006-01-02", c.date)
		if err != nil {
			t.Fatal(err)
		}
		if got := roadmapYear(d); got != c.want {
			t.Errorf("roadmapYear(%s) = %d, want %d", c.date, got, c.want)
		}
	}
}
