package lasagnamaster

// TODO: define the 'PreparationTime()' function
func PreparationTime(layers []string, averageTimePerLayer int) int {
	var timePerLayer = averageTimePerLayer;
	var layersLength = len(layers)
	if(averageTimePerLayer == 0) {
		timePerLayer = 2
	}
	return layersLength * timePerLayer
}

type ingredient struct {
	grams  int
	liters float64
}

var IngredientMap = map[string]ingredient{
	"noodles": {grams: 50},
	"sauce": {liters: 0.2},
}

// TODO: define the 'Quantities()' function
func Quantities(layers []string) (int, float64){
	var noodles int
	var sauce float64

	for _, layer := range layers {
		var ingredient = IngredientMap[layer]
		noodles += ingredient.grams
		sauce += ingredient.liters
	}

	return noodles, sauce
}

// TODO: define the 'AddSecretIngredient()' function
func AddSecretIngredient(friendsList []string, myList []string) {
	var lastItemFriendsList = friendsList[len(friendsList)-1]
	myList[len(myList)-1] = lastItemFriendsList
}

// TODO: define the 'ScaleRecipe()' function
func ScaleRecipe(amountsPerCouple []float64, portions int) []float64 {
	var factor = float64(portions) / 2
	var results = []float64{}

	for _, amount := range amountsPerCouple {
		results = append(results, amount*factor)
	}

	return results
}

// Your first steps could be to read through the tasks, and create
// these functions with their correct parameter lists and return types.
// The function body only needs to contain `panic("")`.
//
// This will make the tests compile, but they will fail.
// You can then implement the function logic one by one and see
// an increasing number of tests passing as you implement more
// functionality.
