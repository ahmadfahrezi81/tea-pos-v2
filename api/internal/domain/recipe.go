package domain

import (
	"regexp"
	"strconv"
	"strings"
)

// The recipe's amounts (task 159) are typed as people say them: "about 40 g", "1 kg", "25 cups", "to taste".
// What can't be read is no error: it is left to the stock checks.

var (
	amountWords = regexp.MustCompile(`(\d+(?:[.,]\d+)*)(?:\s*/\s*(\d+)|\s*(?:-|–|to|sampai)\s*(\d+(?:[.,]\d+)*))?\s*(\p{L}*)`)
	thousands   = regexp.MustCompile(`^[1-9]\d{0,2}([.,]\d{3})+$`)
)

type measure struct {
	name  string
	times float64
}

var measures = map[string]measure{
	"g": {"g", 1}, "gr": {"g", 1}, "gram": {"g", 1}, "grams": {"g", 1},
	"kg": {"g", 1000}, "kilo": {"g", 1000}, "kilos": {"g", 1000}, "kilogram": {"g", 1000}, "kilograms": {"g", 1000},
	"ml": {"ml", 1}, "cc": {"ml", 1}, "mililiter": {"ml", 1}, "milliliter": {"ml", 1}, "millilitre": {"ml", 1},
	"l": {"ml", 1000}, "liter": {"ml", 1000}, "liters": {"ml", 1000}, "litre": {"ml", 1000}, "litres": {"ml", 1000},
	"cup": {"cup", 1}, "cups": {"cup", 1}, "gelas": {"cup", 1},
	"pc": {"pcs", 1}, "pcs": {"pcs", 1}, "piece": {"pcs", 1}, "pieces": {"pcs", 1}, "buah": {"pcs", 1}, "biji": {"pcs", 1},
}

// typedNumber reads "2,5", "2.5" and "1.000" (a thousand, as people here write it).
func typedNumber(s string) float64 {
	if thousands.MatchString(s) {
		s = strings.NewReplacer(".", "", ",", "").Replace(s)
	}
	n, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	if err != nil {
		return 0
	}
	return n
}

// typedAmount is the first amount in s, in grams, ml, or the word it was said in; "40-50" is its middle.
// 0: none there. An empty word: only a number.
func typedAmount(s string) (n float64, in string) {
	m := amountWords.FindStringSubmatch(strings.ToLower(s))
	if m == nil {
		return 0, ""
	}
	n = typedNumber(m[1])
	if part := typedNumber(m[2]); part > 0 {
		n /= part
	}
	if end := typedNumber(m[3]); end > n {
		n = (n + end) / 2
	}
	if u, ok := measures[m[4]]; ok {
		return n * u.times, u.name
	}
	return n, strings.TrimSuffix(m[4], "s")
}

// RecipeCups is how many cups one pack or bottle is enough for: a cup takes amount of what one holds, or holds
// says it in cups. 0: not known.
func RecipeCups(amount, holds string) float64 {
	takes, takesIn := typedAmount(amount)
	has, hasIn := typedAmount(holds)
	cups := 0.0
	switch {
	case has <= 0:
	case hasIn == "cup" && (takes <= 0 || takesIn != "cup" && takesIn != ""):
		cups = has
	case takes > 0 && (takesIn == hasIn || takesIn == "" || hasIn == ""):
		cups = has / takes
	}
	if cups < 1 || cups > 100_000 {
		return 0
	}
	return cups
}

// RecipeGrams is what a cup takes of something counted in grams: "2 g", or only a number. 0: not known.
func RecipeGrams(amount string) float64 {
	n, in := typedAmount(amount)
	if in != "g" && in != "" || n > 10_000 {
		return 0
	}
	return Round3(n)
}
