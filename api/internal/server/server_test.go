package server

import (
	"reflect"
	"testing"
)

func TestNormalizeTags(t *testing.T) {
	got, err := normalizeTags([]string{" #Movies ", "movies", "  ", "Go"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"movies", "go"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("normalizeTags() = %#v, want %#v", got, want)
	}
}

func TestNormalizeTagsRejectsWhitespace(t *testing.T) {
	if _, err := normalizeTags([]string{"two words"}); err == nil {
		t.Fatal("normalizeTags() accepted a tag containing whitespace")
	}
}

func TestValidUUID(t *testing.T) {
	if !validUUID("b3ef84e1-1349-4ad6-b0d4-0a6de30fa610") {
		t.Fatal("validUUID() rejected a valid UUID")
	}
	if validUUID("not-a-uuid") {
		t.Fatal("validUUID() accepted an invalid UUID")
	}
}

func TestEntryOrder(t *testing.T) {
	tests := []struct {
		sortBy    string
		direction string
		want      string
	}{
		{"", "", "e.updated_at DESC, e.id"},
		{"category", "asc", "lower(c.name) ASC NULLS LAST, e.updated_at DESC, e.id"},
		{"tag", "desc", "(SELECT min(tag) FROM unnest(e.tags) AS tag) DESC NULLS LAST, e.updated_at DESC, e.id"},
	}
	for _, test := range tests {
		got, err := entryOrder(test.sortBy, test.direction)
		if err != nil {
			t.Fatalf("entryOrder(%q, %q): %v", test.sortBy, test.direction, err)
		}
		if got != test.want {
			t.Errorf("entryOrder(%q, %q) = %q, want %q", test.sortBy, test.direction, got, test.want)
		}
	}
}

func TestEntryOrderRejectsInvalidValues(t *testing.T) {
	for _, test := range [][2]string{{"body; DROP TABLE entries", "asc"}, {"tag", "random"}} {
		if _, err := entryOrder(test[0], test[1]); err == nil {
			t.Errorf("entryOrder(%q, %q) accepted invalid input", test[0], test[1])
		}
	}
}
