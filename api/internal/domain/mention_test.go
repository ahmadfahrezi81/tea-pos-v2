package domain

import (
	"reflect"
	"testing"
)

func TestMentions(t *testing.T) {
	people := []Person{{"1", "Ahmad"}, {"2", "Ahmad Fahrezi"}, {"3", "Sari"}, {"4", "Sari"}}
	for _, c := range []struct {
		body     string
		everyone bool
		ids      []string
	}{
		{"@Ahmad Fahrezi cek", false, []string{"2"}},
		{"@Ahmad cek", false, []string{"1"}},
		{"@Ahmad, @Ahmad Fahrezi", false, []string{"1", "2"}},
		{"@Sari ya", false, []string{"3", "4"}},
		{"@Sarinah", false, nil},
		{"@everyone hujan", true, nil},
		{"@everyones", false, nil},
		{"no one", false, nil},
		{"a@", false, nil},
	} {
		everyone, ids := Mentions(c.body, people)
		if everyone != c.everyone || !reflect.DeepEqual(ids, c.ids) {
			t.Errorf("%q: %v %v, want %v %v", c.body, everyone, ids, c.everyone, c.ids)
		}
	}
}
