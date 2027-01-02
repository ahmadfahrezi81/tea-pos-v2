package dictation

import (
	_ "embed"
	"encoding/json"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
)

var (
	//go:embed words.json
	wordsFile []byte
	//go:embed about.json
	aboutFile []byte
)

// Words people say here that are heard wrong without help (words.json). The stores' and drinks' names
// come from the database.
var Words = read[[]string]("words.json", wordsFile)

// About tells Soniox what people talk about (about.json), so "per store" is not heard as "for store".
var About = read[[]contract.DictationAbout]("about.json", aboutFile)

func read[T any](name string, file []byte) (out T) {
	if err := json.Unmarshal(file, &out); err != nil {
		panic(name + ": " + err.Error())
	}
	return out
}
