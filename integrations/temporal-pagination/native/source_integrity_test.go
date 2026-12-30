package collection

import (
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
)

func TestExactPinnedSourceFiles(t *testing.T) {
	for file, expected := range map[string]string{
		"paging_iterator.go": "5eced213fed87c6aa8a12bc21e34b8b4f3cfe57cd300446416f8e8318257028b",
		"iterator.go":        "173f7ea98998b058ac1c393701b27d2a99791aa98eb0f525b11847c40d94f453",
		"LICENSE":            "6aab9afd99ceb1dcaf6a0d91386b46baef9bce17ae4006044e0f231e31430b69",
	} {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(raw)); got != expected {
			t.Fatalf("native source drift %s: %s", file, got)
		}
	}
}
