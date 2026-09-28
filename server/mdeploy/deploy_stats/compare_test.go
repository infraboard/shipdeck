package deploystats

import (
	"reflect"
	"testing"
)

func TestNormalizeCompareKeys(t *testing.T) {
	got := NormalizeCompareKeys([]string{" a ", "", "b", "a", "c", "d", "e", "f"}, 5)
	want := []string{"a", "b", "c", "d", "e"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
}

func TestParseCompareKeysCSV(t *testing.T) {
	got := NormalizeCompareKeys(ParseCompareKeysCSV("x, y,,z"), 5)
	want := []string{"x", "y", "z"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
}
