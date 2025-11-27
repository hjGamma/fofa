package fofa

import (
	"testing"
)

func TestFofaSearch(t *testing.T) {
	client := NewClient("b29975b0fa1021f744b008181cce5e35", "")
	results, err := client.Search("domain:baidu.com", 100)
	if err != nil {
		t.Fatalf("Failed to search: %v", err)
	}
	if len(results) == 0 {
		t.Fatalf("No results found")
	}
}
