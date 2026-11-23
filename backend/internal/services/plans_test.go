package services

import (
	"testing"
	"time"
)

func TestNextPlanDateKeepsCalendarAnchor(t *testing.T) {
	date, _ := time.Parse("2006-01-02", "2027-01-31")
	for _, want := range []string{"2027-02-28", "2027-03-31", "2027-04-30", "2027-05-31"} {
		date = NextPlanDate(date, "monthly", 31)
		if date.Format("2006-01-02") != want {
			t.Fatal("monthly drift", date, want)
		}
	}
	date, _ = time.Parse("2006-01-02", "2028-02-29")
	for _, want := range []string{"2029-02-28", "2030-02-28", "2031-02-28", "2032-02-29"} {
		date = NextPlanDate(date, "yearly", 29)
		if date.Format("2006-01-02") != want {
			t.Fatal("yearly drift", date, want)
		}
	}
}
