package blackjack

var cardValues = map[string]int{
	"ace": 11,
	"king": 10, "queen": 10, "jack": 10, "ten": 10,
	"nine": 9,
	"eight": 8,
	"seven": 7,
	"six": 6,
	"five": 5,
	"four": 4,
	"three": 3,
	"two": 2,
}
var decisions = map[string]string{
	"stand": "S",
	"hit": "H",
	"split": "P",
	"autoWin": "W",
}
// ParseCard returns the integer value of a card following blackjack ruleset.
func ParseCard(card string) int {
	return cardValues[card]; 
}

// FirstTurn returns the decision for the first turn, given two cards of the
// player and one card of the dealer.
func FirstTurn(card1, card2, dealerCard string) string {
	var bothAces = card1 == "ace" && card2 == "ace"
	if(bothAces) {
		return decisions["split"]
	}

	var cardTotals = ParseCard(card1) + ParseCard(card2)
	var dealerParsed = ParseCard(dealerCard)
	var between17and20 = cardTotals >= 17 && cardTotals <= 20
	var between12and16 = cardTotals >= 12 && cardTotals <= 16
	var cardsTotal21 = cardTotals == 21
	var dealerHigherThan7 = dealerParsed >= 7
	var dealerHigherThan10 = dealerParsed >= 10
	var standResult = decisions["stand"]

	if(cardsTotal21) {
		if(dealerHigherThan10) {
			return standResult
		}
		return decisions["autoWin"]
	}
	if(between17and20 || (between12and16 && !dealerHigherThan7)) {
		return standResult
	}
	return decisions["hit"]
}
