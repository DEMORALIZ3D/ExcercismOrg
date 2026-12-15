package birdwatcher

//for loop, init varibale, run while, after each run
// for var index = 1; index < 10, index++ {}

// TotalBirdCount return the total bird count by summing
// the individual day's counts.
func TotalBirdCount(birdsPerDay []int) int {
	var totalBirdCount int
	var birdsLength = len(birdsPerDay)
	for bi := 0; bi < birdsLength; bi++ {
		totalBirdCount = totalBirdCount + birdsPerDay[bi]
	}

	return totalBirdCount
}

// BirdsInWeek returns the total bird count by summing
// only the items belonging to the given week.
func BirdsInWeek(birdsPerDay []int, week int) int {
	var weekStartOffsetDays = (week - 1) * 7
	var weekEndOffsetDays = weekStartOffsetDays + 7
	var currentWeek = birdsPerDay[weekStartOffsetDays:weekEndOffsetDays]
	var result = TotalBirdCount(currentWeek);

	return result
}

// FixBirdCountLog returns the bird counts after correcting
// the bird counts for alternate days.
func FixBirdCountLog(birdsPerDay []int) []int {
	var birdsPerDayLength = len(birdsPerDay)
	
	for i := 0; i < birdsPerDayLength; i++ {
		if(i%2 == 0) {
			birdsPerDay[i]++
		}
	}

	return birdsPerDay
}
