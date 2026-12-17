package chessboard

// Declare a type named File which stores if a square is occupied by a piece - this will be a slice of bools
type File []bool

// Declare a type named Chessboard which contains a map of eight Files, accessed with keys from "A" to "H"

type Chessboard map[string]File

// CountInFile returns how many squares are occupied in the chessboard,
// within the given file.
func CountInFile(cb Chessboard, file string) int {
	var value int
	for _, occupiedCell := range cb[file] {
		if occupiedCell {
			value++
		}
	}
	return value
}

// CountInRank returns how many squares are occupied in the chessboard,
// within the given rank.
func CountInRank(cb Chessboard, rank int) int {
	var value int
	var adjustedRank = rank - 1
	if(rank<1 || rank > len(cb)) {
		return 0
	}
	for _, row := range cb{
		if(row[adjustedRank]) {
			 value++
		}
	}
	return value
}

// CountAll should count how many squares are present in the chessboard.
func CountAll(cb Chessboard) int {
	var value int
	for _, row := range cb{
		// cb[A]
		for range row {
			value++
		}
	}
	return value
}

// CountOccupied returns how many squares are occupied in the chessboard.
func CountOccupied(cb Chessboard) int {
	var value int
	for _, row := range cb{
		// cb[A]
		for _, cell := range row {
			if cell {
				value++
			}
		}
	}
	return value
}
