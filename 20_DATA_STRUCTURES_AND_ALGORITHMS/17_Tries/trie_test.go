package tries

import "testing"

func TestTrie(t *testing.T) {
	tr := NewTrie()
	tr.Insert("google")
	if !tr.Search("google") || tr.Search("goo") || !tr.StartsWith("goo") {
		t.Fatal("trie checks failed")
	}
}
