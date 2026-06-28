package adventdata

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestOriginalSourceIntegrity(t *testing.T) {
	t.Parallel()

	want := map[string]string{
		"advdat.77-03-11": "fcd20b624a8fc981f7d3e50d47184b01d9052d3bded024bfcb52f5ceb65c1212",
		"advf4.77-03-11":  "ee9e39253d6dab5c76ae2db5f1212e6c86271dc1641d7fc30f748e47abd418f8",
	}

	for name, wantHash := range want {
		name, wantHash := name, wantHash
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			contents, err := os.ReadFile(filepath.Join("..", "..", "original", name))
			if err != nil {
				t.Fatalf("read original source: %v", err)
			}

			got := fmt.Sprintf("%x", sha256.Sum256(contents))
			if got != wantHash {
				t.Fatalf("SHA-256 = %s, want %s", got, wantHash)
			}
		})
	}
}
