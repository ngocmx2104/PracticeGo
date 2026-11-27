package searchsuggestions

import (
	"reflect"
	"testing"
)

func TestSuggestedProducts(t *testing.T) {
	prods := []string{"mobile", "mouse", "moneypot", "monitor", "mousepad"}
	got := SuggestedProducts(prods, "mouse")
	want := [][]string{
		{"mobile", "moneypot", "monitor"},
		{"mobile", "moneypot", "monitor"},
		{"mouse", "mousepad"},
		{"mouse", "mousepad"},
		{"mouse", "mousepad"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
