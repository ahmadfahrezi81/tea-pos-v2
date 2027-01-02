package domain

import (
	"slices"
	"strings"
	"unicode"
)

var (
	indonesian = wordSet(`ada aja aku apa atau baru banget beli beliin belum benar berapa betul bilang bisa bukan catat cek
		coba dan dari dengan di dibeli dibayar eh ga gak gimana gula habis hari hitung ini isi itu jadi juga kalau kami kamu
		kapan karung kas kasih ke kemarin kenapa kilo kirim kita koma lagi lupa masih masuk mau minggu nggak pakai pake punya sama salah
		sampai satu saya sedotan sejak sekarang semua setelah setelahnya setengah siapa sisa sudah tadi tanpa tapi tidak
		tinggal tolong totalnya tunai udah untuk yang ya`)
	english = wordSet(`a about add all also and are at bought buy can check cost count did do for from good have how i in is
		it its just left make me morning my no not now of ok okay on one only out paid please post put record save say some
		tell than that the them there these they this to today tomorrow total two update was we were what with yes yesterday
		you your`)
	// Said on their own these tell nothing: a pocket is called Tunai in an English chat too, and everyone says ok.
	neutral = wordSet(`gula kas karung ok okay sedotan tunai`)
)

func wordSet(words string) map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.Fields(words) {
		set[w] = true
	}
	return set
}

func wordsIn(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) })
}

// Language is what a short message is written in, "id" or "en", or "" when its words don't tell.
func Language(text string) string {
	var id, en int
	for _, w := range wordsIn(text) {
		// kasnya, gajinya: no English word ends like that.
		if indonesian[w] || len(w) > 5 && strings.HasSuffix(w, "nya") {
			id++
		}
		if english[w] {
			en++
		}
	}
	switch {
	case id > en:
		return "id"
	case en > id:
		return "en"
	}
	return ""
}

// LanguageAfter is Language for a message that carries on a chat, before being what was said there,
// newest first: one that only names something (Tunai, Kedai Melati), or ok, is in the chat's language.
func LanguageAfter(text string, before []string) string {
	if !tellsNothing(text) {
		return Language(text)
	}
	for _, b := range before {
		if lang := Language(b); lang != "" && !tellsNothing(b) {
			return lang
		}
	}
	return Language(text)
}

// tellsNothing: at most three words, and none that tells a language.
func tellsNothing(text string) bool {
	words := wordsIn(text)
	return len(words) <= 3 && !slices.ContainsFunc(words, func(w string) bool {
		return !neutral[w] && Language(w) != ""
	})
}
