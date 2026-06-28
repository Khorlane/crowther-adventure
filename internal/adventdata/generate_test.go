package adventdata

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateIsDeterministic(t *testing.T) {
	doc := parseOriginalForTest(t)

	first, err := Generate(doc, "advdat.77-03-11")
	if err != nil {
		t.Fatalf("first Generate: %v", err)
	}
	second, err := Generate(doc, "advdat.77-03-11")
	if err != nil {
		t.Fatalf("second Generate: %v", err)
	}

	for _, name := range []string{WorldFilename, ProvenanceFilename} {
		if !bytes.Equal(first[name], second[name]) {
			t.Errorf("%s differs between identical generations", name)
		}
	}
}

func TestGeneratedFilesAreCurrent(t *testing.T) {
	doc := parseOriginalForTest(t)
	want, err := Generate(doc, "advdat.77-03-11")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	for _, name := range []string{WorldFilename, ProvenanceFilename} {
		got, err := os.ReadFile(filepath.Join("..", "generated", name))
		if err != nil {
			t.Fatalf("read committed %s: %v; run go generate ./...", name, err)
		}
		if !bytes.Equal(got, want[name]) {
			t.Errorf("%s is stale; run go generate ./...", name)
		}
	}
}

func TestGeneratedProvenanceContainsOriginalHash(t *testing.T) {
	doc := parseOriginalForTest(t)
	files, err := Generate(doc, "advdat.77-03-11")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	want := []byte("fcd20b624a8fc981f7d3e50d47184b01d9052d3bded024bfcb52f5ceb65c1212")
	if !bytes.Contains(files[ProvenanceFilename], want) {
		t.Fatalf("generated provenance does not contain original SHA-256")
	}
}
