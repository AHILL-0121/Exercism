package allergies

var allergens = []string{
	"eggs",
	"peanuts",
	"shellfish",
	"strawberries",
	"tomatoes",
	"chocolate",
	"pollen",
	"cats",
}

func Allergies(allergies uint) []string {
	result := []string{}
	for i, name := range allergens {
		if allergies&(1<<uint(i)) != 0 {
			result = append(result, name)
		}
	}
	return result
}

func AllergicTo(allergies uint, allergen string) bool {
	for i, name := range allergens {
		if name == allergen {
			return allergies&(1<<uint(i)) != 0
		}
	}
	return false
}