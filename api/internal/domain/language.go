package domain

import (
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
)

func wordSet(words string) map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.Fields(words) {
		set[w] = true
	}
	return set
}

// Language is what a short message is written in, "id" or "en", or "" when its words don't tell.
func Language(text string) string {
	var id, en int
	for _, w := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) }) {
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
