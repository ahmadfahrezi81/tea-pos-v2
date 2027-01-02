package domain

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	figures     = regexp.MustCompile(`\d+(?:[.,:]\d+)*`)
	grouped     = regexp.MustCompile(`^\d{1,3}(?:[.,]\d{3})+$`)
	separators  = strings.NewReplacer(".", "", ",", "")
	letters     = regexp.MustCompile(`\p{L}+`)
	numberWords = wordSet(`nol satu dua tiga empat lima enam tujuh delapan sembilan sepuluh sebelas belas puluh
		ratus seratus ribu seribu rb juta sejuta jt setengah
		zero one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen
		seventeen eighteen nineteen twenty thirty forty fifty sixty seventy eighty ninety hundred thousand
		million half`)
)

// RecapKeeps: a clean version may stand in for what was said (task 174). It has no number nobody said,
// and is not clearly longer, which would be an answer.
func RecapKeeps(said, clean string) bool {
	if clean == "" || utf8.RuneCountInString(clean) > utf8.RuneCountInString(said)*5/4+20 {
		return false
	}
	heard := numbersIn(said)
	for n := range numbersIn(clean) {
		if !heard[n] {
			return false
		}
	}
	return true
}

// numbersIn: figures (90.000 and 90,000 are one) and number words, each as it is written.
func numbersIn(text string) map[string]bool {
	found := map[string]bool{}
	for _, f := range figures.FindAllString(text, -1) {
		if grouped.MatchString(f) {
			f = separators.Replace(f)
		}
		found[f] = true
	}
	for _, w := range letters.FindAllString(strings.ToLower(text), -1) {
		if numberWords[w] {
			found[w] = true
		}
	}
	return found
}
