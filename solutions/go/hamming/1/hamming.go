package hamming

import "errors"

func Distance(a, b string) (int, error) {
	var count int;
	if len(a) != len(b) {
		return 0, errors.New("strands must be of equal length")
	}

	for stringAIndex := range a {
		if(a[stringAIndex] != b[stringAIndex]) {
			count++
		}
	}
	return count, nil;
}
