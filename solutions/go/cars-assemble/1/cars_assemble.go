package cars

const divideBy = float64(100)

const carsPerGroup uint = 95000;
const perCar uint = 10000;
const thresholdToGroup uint = 10

// CalculateWorkingCarsPerHour calculates how many working cars are
// produced by the assembly line every hour.
func CalculateWorkingCarsPerHour(productionRate int, successRate float64) float64 {
	// work out percentge of number. 
	return (float64(productionRate) * successRate) / divideBy
}

// CalculateWorkingCarsPerMinute calculates how many working cars are
// produced by the assembly line every minute.
func CalculateWorkingCarsPerMinute(productionRate int, successRate float64) int {
	var ratePerMinuite = productionRate / 60; // X per min
	return int((float64(ratePerMinuite) * successRate) / divideBy)
}

// CalculateCost works out the cost of producing the given number of cars.
func CalculateCost(carsCount int) uint {
	var carsCountUInt = uint(carsCount);
	if(carsCountUInt == 0) {
		return uint(0)
	} else {
		var carsWholePerHour = carsCountUInt / thresholdToGroup
		var remainder = carsCountUInt - (carsWholePerHour * thresholdToGroup)
		var remainderValue = remainder * perCar;
		var groupValue = carsWholePerHour * carsPerGroup 
		return groupValue + remainderValue
	}
}
