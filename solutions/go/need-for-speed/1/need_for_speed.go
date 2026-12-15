package speed

// TODO: define the 'Car' type struct
type Car struct {
	battery int
	batteryDrain int
	speed int
	distance int
}

// NewCar creates a new remote controlled car with full battery and given specifications.
func NewCar(speed, batteryDrain int) Car {
	return Car{
		batteryDrain: batteryDrain,
		speed: speed,
		battery: 100,
	}
}

// TODO: define the 'Track' type struct
type Track struct {
	distance int
}

// NewTrack creates a new track
func NewTrack(distance int) Track {
	return Track{
		distance: distance,
	}
}

// Drive drives the car one time. If there is not enough battery to drive one more time,
// the car will not move.
func Drive(car Car) Car {
	var distanceTravelled = car.speed // distance per button press
	var totalVehicleDistance = car.distance // total distance accumilated so far
	var batteryDrainPerGo = car.batteryDrain // How much battery drains per button press
	var currentBattery = car.battery // battery at current point (when pressing go)

	var batteryLevelAfterGo = currentBattery - batteryDrainPerGo
	var totalDistanceTraveled = totalVehicleDistance + distanceTravelled

	if(batteryLevelAfterGo < 0) {
		return car
	} else {
		car.battery = batteryLevelAfterGo
	}
	car.distance = totalDistanceTraveled
	return car
}

// CanFinish checks if a car is able to finish a certain track.
func CanFinish(car Car, track Track) bool {
	var distanceTravelled = car.speed // distance per button press
	var totalVehicleDistance = car.distance // total distance accumilated so far
	var batteryDrainPerGo = car.batteryDrain // How much battery drains per button press
	var currentBattery = car.battery // battery at current point (when pressing go)

	var trackLength = track.distance
	
	var totalDistanceThisRun = distanceTravelled + totalVehicleDistance
	var trackRemaining = trackLength - totalDistanceThisRun

	var totalRunsInBatteryLeft = currentBattery / batteryDrainPerGo //16
	var totalDistanceWithBattery = totalRunsInBatteryLeft * distanceTravelled //32

	if(trackRemaining <= 0 || totalRunsInBatteryLeft <= 0 || totalDistanceWithBattery < trackLength) {
		return false
	}
	return true
}
