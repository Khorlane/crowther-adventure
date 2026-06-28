package game

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestGoldenTranscripts(t *testing.T) {
	for _, name := range []string{"smoke", "startup-no", "startup-yes", "surface-building", "unknown-word"} {
		t.Run(name, func(t *testing.T) {
			input, err := os.Open(filepath.Join("..", "..", "testdata", "scripts", name+".in"))
			if err != nil {
				t.Fatalf("open input: %v", err)
			}
			defer input.Close()

			want, err := os.ReadFile(filepath.Join("..", "..", "testdata", "golden", name+".out"))
			if err != nil {
				t.Fatalf("read golden transcript: %v", err)
			}

			var got bytes.Buffer
			if err := run(input, &got, func() float64 { return 0 }); err != nil {
				t.Fatalf("run engine: %v", err)
			}

			if !bytes.Equal(got.Bytes(), want) {
				t.Fatalf("transcript mismatch\n--- got ---\n%q\n--- want ---\n%q", got.Bytes(), want)
			}
		})
	}
}
