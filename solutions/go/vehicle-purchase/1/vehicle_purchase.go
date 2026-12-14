package purchase
import "strings"

// NeedsLicense determines whether a license is needed to drive a type of vehicle. Only "car" and "truck" require a license.
func NeedsLicense(kind string) bool {
	var vehicleType = strings.ToLower(kind);
	if(vehicleType == "car" || vehicleType == "truck") {
		return true
	}

	return false
}

// ChooseVehicle recommends a vehicle for selection. It always recommends the vehicle that comes first in lexicographical order.
func ChooseVehicle(option1, option2 string) string {
	var result string
	var maxIndexToCheck = len(option1)
	const returnString = " is clearly the better choice."
	if len(option2) < maxIndexToCheck {
		maxIndexToCheck = len(option2)
	}

	for index := 0; index < maxIndexToCheck; index = index + 1 {
		var currentOpt1Char = option1[index]
		var currentOpt2Char = option2[index]
		var charsNotSame = currentOpt1Char != currentOpt2Char

		if charsNotSame {
			if currentOpt1Char < currentOpt2Char {
				result = option1 
			} else {
				result = option2
			}
			break;
		}
	}

	if len(result) == 0 {
		if len(option1) <= len(option2) {
			result = option1
		} else {
			result = option2
		}
	}
	return result + returnString
}

const base10 = 100;


// CalculateResellPrice calculates how much a vehicle can resell for at a certain age.
func CalculateResellPrice(originalPrice, age float64) float64 {
	var discount float64 = 0;
	switch {
		case age < 3:
			discount = 80
		case age < 10:
			discount = 70
		default:
			discount = 50
	}

	return (originalPrice * discount) / base10
}
