package collatzconjecture

import "errors"

func Stepper(n, steps int) int {
	var nextStep = steps+1
	if(n == 1) {
		return steps
	}
	if(n % 2 == 0) {
		return Stepper(n/2, nextStep)
	} else {
		return Stepper((n*3)+1, nextStep)
	}
}

func CollatzConjecture(n int) (int, error) {
	
	if(n < 1) {
		return 0, errors.New("Number must be more than 0")
	}
	return Stepper(n, 0), nil
}
