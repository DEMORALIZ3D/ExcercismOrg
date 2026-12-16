package booking

import "time"
import "fmt"

// Schedule returns a time.Time from a string containing a date.
func Schedule(date string) time.Time {
	const layout = "1/2/2006 15:04:05"
	var timeObject, _ = time.Parse(layout, date)
	return timeObject
}

// HasPassed returns whether a date has passed.
func HasPassed(date string) bool {
	const layout = "January 2, 2006 15:04:05"
	var timeObject, _ = time.Parse(layout, date)
	return timeObject.Before(time.Now())
}

// IsAfternoonAppointment returns whether a time is in the afternoon.
func IsAfternoonAppointment(date string) bool {
	const layout = "Monday, January 2, 2006 15:04:05"
	var timeOutput, _ = time.Parse(layout, date)
	var currentHour = timeOutput.Hour()
	return currentHour >= 12 && currentHour < 18
}

// Description returns a formatted string of the appointment time.
func Description(date string) string {
	const layout = "1/2/2006 15:04:05"
	var timeObject, _ = time.Parse(layout, date)
	var timeDisplay = timeObject.Format("15:04")
	var dateDisplay = timeObject.Format("Monday, January 2, 2006")
	var output = fmt.Sprintf("You have an appointment on %v, at %v.", dateDisplay, timeDisplay)
	return output
}

// AnniversaryDate returns a Time with this year's anniversary.
func AnniversaryDate() time.Time {
	var now = time.Now()
	return time.Date(now.Year(), time.September, 15, 0, 0, 0, 0, time.UTC)
}
