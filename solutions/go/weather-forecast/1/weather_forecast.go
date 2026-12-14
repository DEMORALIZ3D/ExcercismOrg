// Package weather provides tools to access forcasting for cities.
package weather

var (
	// CurrentCondition = conatiners the users current weather cycle.
	CurrentCondition string
	// CurrentLocation = contains the users current city.
	CurrentLocation  string 
)

// Forecast function accepts city and condition strings and returns a string.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
