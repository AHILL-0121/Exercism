package twelvedays

import "strings"

var gifts = []string{
	"a Partridge in a Pear Tree",
	"two Turtle Doves",
	"three French Hens",
	"four Calling Birds",
	"five Gold Rings",
	"six Geese-a-Laying",
	"seven Swans-a-Swimming",
	"eight Maids-a-Milking",
	"nine Ladies Dancing",
	"ten Lords-a-Leaping",
	"eleven Pipers Piping",
	"twelve Drummers Drumming",
}

var ordinals = []string{
	"first", "second", "third", "fourth", "fifth", "sixth",
	"seventh", "eighth", "ninth", "tenth", "eleventh", "twelfth",
}

func Verse(i int) string {
	items := make([]string, 0, i)
	for d := i - 1; d >= 0; d-- {
		items = append(items, gifts[d])
	}
	if i > 1 {
		items[len(items)-1] = "and " + items[len(items)-1]
	}
	return "On the " + ordinals[i-1] + " day of Christmas my true love gave to me: " +
		strings.Join(items, ", ") + "."
}

func Song() string {
	verses := make([]string, 12)
	for i := 1; i <= 12; i++ {
		verses[i-1] = Verse(i)
	}
	return strings.Join(verses, "\n")
}