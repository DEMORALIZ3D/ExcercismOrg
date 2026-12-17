package raindrops

import "strconv"

func DivisibleByModulo(number, modulo int) bool {
	return number % modulo == 0
}

func Convert(number int) string {
	var result string
	if(DivisibleByModulo(number, 3)) {
		result = result + "Pling"
	}	
	if(DivisibleByModulo(number, 5)) {
		result = result + "Plang"
	}
	if(DivisibleByModulo(number, 7)) {
		result = result + "Plong"
	}
	if(len(result) == 0) {
		result = strconv.Itoa(number)
	}

	return result
}
