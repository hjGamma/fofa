package fofa

import (
	"testing"
)

func TestFofaSearch(t *testing.T) {
	client := NewClient("0f54db9624c2d28f5148594eaa45ecb9", "")
	results, err := client.Search("domain:baidu.com", 100)
	if err != nil {
		t.Fatalf("Failed to search: %v", err)
	}
	if len(results) == 0 {
		t.Fatalf("No results found")
	}
}
