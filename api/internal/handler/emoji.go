package handler

import (
	_ "embed"
	"encoding/json"
)

// The picker's emoji (packages/chat/emoji/short.json, copied by generate): the reactions Go takes.
//
//go:embed emoji.json
var emojiJSON []byte

var reactionEmoji = func() map[string]bool {
	var list []struct {
		E string `json:"e"`
	}
	if err := json.Unmarshal(emojiJSON, &list); err != nil {
		panic(err)
	}
	set := make(map[string]bool, len(list))
	for _, x := range list {
		set[x.E] = true
	}
	return set
}()
