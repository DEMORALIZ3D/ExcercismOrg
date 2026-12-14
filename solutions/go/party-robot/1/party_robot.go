package partyrobot
import "strconv"
import "fmt"

// Welcome greets a person by name.
func Welcome(name string) string {
	return "Welcome to my party, " + name + "!";
}

// HappyBirthday wishes happy birthday to the birthday person and exclaims their age.
func HappyBirthday(name string, age int) string {
	return "Happy birthday " + name + "! You are now " + strconv.Itoa(age) + " years old!"
}

// AssignTable assigns a table to each guest.
func AssignTable(name string, table int, neighbor, direction string, distance float64) string {
	var distanceAsString = strconv.FormatFloat(distance, 'f', 1, 64);
	var tableAsString = fmt.Sprintf("%03d", table)
	var welcome = Welcome(name) + "\n";
	var tableString = "You have been assigned to table " + tableAsString + ".";
	var directionString = " Your table is " + direction + ",";
	var distanceString = " exactly " + distanceAsString + " meters from here.\n"
	var neighbourString = "You will be sitting next to " + neighbor + "."
	return welcome + tableString + directionString + distanceString + neighbourString
}
