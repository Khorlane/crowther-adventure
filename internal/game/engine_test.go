package game

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestSmokeTranscript(t *testing.T) {
	input, err := os.Open(filepath.Join("..", "..", "testdata", "scripts", "smoke.in"))
	if err != nil {
		t.Fatalf("open smoke input: %v", err)
	}
	defer input.Close()

	want, err := os.ReadFile(filepath.Join("..", "..", "testdata", "golden", "smoke.out"))
	if err != nil {
		t.Fatalf("read golden transcript: %v", err)
	}

	var got bytes.Buffer
	if err := Run(input, &got); err != nil {
		t.Fatalf("run engine: %v", err)
	}

	if !bytes.Equal(got.Bytes(), want) {
		t.Fatalf("transcript mismatch\n--- got ---\n%q\n--- want ---\n%q", got.Bytes(), want)
	}
}
