package cmd

import "time"

// currentWeek returns the Monday and Sunday of the current ISO week as ISO date strings.
func currentWeek() (monday, sunday string) {
	now := time.Now()
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7 // Sunday → 7 so Monday = weekday-1
	}
	mon := now.AddDate(0, 0, -(weekday - 1))
	sun := mon.AddDate(0, 0, 6)
	return mon.Format("2006-01-02"), sun.Format("2006-01-02")
}
