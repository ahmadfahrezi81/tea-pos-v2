package dictation

import (
	_ "embed"
	"encoding/json"
)

//go:embed words.json
var wordsFile []byte

// Words people say here that are heard wrong without help (words.json). The stores' and drinks' names
// come from the database.
var Words = func() (words []string) {
	if err := json.Unmarshal(wordsFile, &words); err != nil {
		panic("words.json: " + err.Error())
	}
	return words
}()
