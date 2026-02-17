package piscine

type food struct {
	preptime int
}

func FoodDeliveryTime(order string) int {
	var meal food
	if order == "chips" {
		meal.preptime = 10
	} else if order == "nuggets" {
		meal.preptime = 12
	} else if order == "burger" {
		meal.preptime = 15
	} else {
		meal.preptime = 404
	}
	return meal.preptime
}
