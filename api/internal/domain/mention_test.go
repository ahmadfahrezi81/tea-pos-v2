package domain

import (
	"reflect"
	"testing"
)

func TestMentions(t *testing.T) {
	names := []string{"Ahmad", "Ahmad Fahrezi", "Sari", "Sari"}
	for _, c := range []struct {
		body     string
		everyone bool
		named    []int
	}{
		{"@Ahmad Fahrezi cek", false, []int{1}},
		{"@Ahmad cek", false, []int{0}},
		{"@Ahmad, @Ahmad Fahrezi", false, []int{0, 1}},
		{"@Sari ya", false, []int{2, 3}},
		{"@Sarinah", false, nil},
		{"@everyone hujan", true, nil},
		{"@everyones", false, nil},
		{"no one", false, nil},
		{"a@", false, nil},
	} {
		everyone, named := Mentions(c.body, names)
		if everyone != c.everyone || !reflect.DeepEqual(named, c.named) {
			t.Errorf("%q: %v %v, want %v %v", c.body, everyone, named, c.everyone, c.named)
		}
	}
}

func TestTagsAssistant(t *testing.T) {
	names := []string{"Ani", "Assistant Budi"}
	for body, want := range map[string]bool{
		"@Assistant 5 lychee": true, "@assistant, berapa?": true, "sisa 5 @Asisten": true,
		"Assistant 5": false, "@Assistants": false, "@Assistant Budi beli gula": false, "@Ani": false,
	} {
		if got := TagsAssistant(body, names); got != want {
			t.Errorf("%q: %v", body, got)
		}
	}
}
