package implementtrie

import "testing"

func TestTrie(t *testing.T) {
	tr := NewTrie()
	tr.Insert("apple")
	if !tr.Search("apple") {
		t.Fatal("expected Search(apple) = true")
	}
	if tr.Search("app") {
		t.Fatal("expected Search(app) = false")
	}
	if !tr.StartsWith("app") {
		t.Fatal("expected StartsWith(app) = true")
	}
	tr.Insert("app")
	if !tr.Search("app") {
		t.Fatal("expected Search(app) = true after insert")
	}
}
