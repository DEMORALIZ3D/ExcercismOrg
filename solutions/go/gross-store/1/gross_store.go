package gross

var unitMatrix = map[string]int {
	"quarter_of_a_dozen": 3,
	"half_of_a_dozen": 6,
	"dozen": 12,
	"small_gross": 120,
	"gross": 144,
	"great_gross": 1728,
}

// Units stores the Gross Store unit measurements.
func Units() map[string]int {
	return unitMatrix
}

// NewBill creates a new bill.
func NewBill() map[string]int {
	return map[string]int{}
}

// AddItem adds an item to customer bill.
func AddItem(bill, units map[string]int, item, unit string) bool {
	var amount, ok = units[unit]
	if(!ok) {
		return false
	}
	bill[item] += amount
	return true
}

// RemoveItem removes an item from customer bill.
func RemoveItem(bill, units map[string]int, item, unit string) bool {
	var returnValue = true
	var amount, unitsOk = units[unit]
	var billItem, billOk = bill[item]
	if(!unitsOk || !billOk || billItem < amount) {
		returnValue = false
	} else if(amount == billItem) {
		delete(bill, item)
	} else {
		bill[item] -= amount
	}
	return returnValue
}

// GetItem returns the quantity of an item that the customer has in his/her bill.
func GetItem(bill map[string]int, item string) (int, bool) {
	var amount, ok = bill[item]
	return amount, ok
}
