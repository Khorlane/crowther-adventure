package adventdata

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseOriginalData(t *testing.T) {
	path := filepath.Join("..", "..", "original", "advdat.77-03-11")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read original data: %v", err)
	}

	doc, err := Parse(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if !bytes.Equal(doc.Bytes(), raw) {
		t.Fatal("Document.Bytes did not preserve the original input exactly")
	}
	if got, want := len(doc.SourceLines), 733; got != want {
		t.Fatalf("source line count = %d, want %d", got, want)
	}
	if got, want := len(doc.Sections), 6; got != want {
		t.Fatalf("section count = %d, want %d", got, want)
	}
	if doc.End.Number != 733 || doc.End.Raw != "0" {
		t.Fatalf("end marker = %#v, want line 733 containing 0", doc.End)
	}

	wantSectionLines := []int{150, 27, 195, 193, 23, 132}
	for i, section := range doc.Sections {
		if section.Kind != SectionKind(i+1) {
			t.Errorf("section %d kind = %d, want %d", i, section.Kind, i+1)
		}
		if got, want := len(section.Lines), wantSectionLines[i]; got != want {
			t.Errorf("section %d physical records = %d, want %d", i+1, got, want)
		}
	}

	assertLength(t, "long descriptions", len(doc.LongDescriptions), 149)
	assertLength(t, "short descriptions", len(doc.ShortDescriptions), 27)
	assertLength(t, "travel records", len(doc.Travel), 195)
	assertLength(t, "vocabulary records", len(doc.Vocabulary), 193)
	assertLength(t, "object descriptions", len(doc.ObjectDescriptions), 23)
	assertLength(t, "messages", len(doc.Messages), 132)
}

func TestParseOriginalDataSelectedRecords(t *testing.T) {
	doc := parseOriginalForTest(t)

	firstLong := doc.LongDescriptions[0]
	if firstLong.ID != 1 || firstLong.Source.Number != 2 ||
		firstLong.Text != " YOU ARE STANDING AT THE END OF A ROAD BEFORE A SMALL BRICK" {
		t.Fatalf("first long-description line = %#v", firstLong)
	}

	firstTravel := doc.Travel[0]
	if firstTravel.SourceRoom != 1 || firstTravel.Destination != 2 ||
		!equalInts(firstTravel.MovementCodes, []int{2, 44}) || firstTravel.Source.Number != 183 {
		t.Fatalf("first travel record = %#v", firstTravel)
	}

	firstWord := doc.Vocabulary[0]
	lastWord := doc.Vocabulary[len(doc.Vocabulary)-1]
	if firstWord.Code != 2 || firstWord.Token != "ROAD" || firstWord.Source.Number != 380 {
		t.Fatalf("first vocabulary record = %#v", firstWord)
	}
	if lastWord.Code != 3009 || lastWord.Token != "FUCK" || lastWord.Source.Number != 572 {
		t.Fatalf("last vocabulary record = %#v", lastWord)
	}

	if got := doc.ObjectDescriptions[0]; got.ID != 201 || got.Source.Number != 575 {
		t.Fatalf("first object-description line = %#v", got)
	}
	if got := doc.Messages[len(doc.Messages)-1]; got.ID != 80 || got.Text != " WHICH WAY?" || got.Source.Number != 731 {
		t.Fatalf("last message line = %#v", got)
	}
}

func TestParsePreservesArchaeologicalEdgeCases(t *testing.T) {
	doc := parseOriginalForTest(t)

	blank := doc.Sections[0].Lines[57]
	if blank.Number != 59 || blank.Raw != "" {
		t.Fatalf("section-one blank line = %#v, want empty source line 59", blank)
	}

	var movement305, destination314 bool
	for _, record := range doc.Travel {
		if record.Destination == 314 {
			destination314 = true
		}
		for _, code := range record.MovementCodes {
			if code == 305 {
				movement305 = true
			}
		}
	}
	if !movement305 || !destination314 {
		t.Fatalf("special travel values preserved: movement 305=%v, destination 314=%v", movement305, destination314)
	}

	rockCodes := make([]int, 0, 2)
	for _, record := range doc.Vocabulary {
		if record.Token == "ROCK" {
			rockCodes = append(rockCodes, record.Code)
		}
	}
	if !equalInts(rockCodes, []int{15, 1018}) {
		t.Fatalf("ROCK vocabulary codes = %v, want [15 1018] in source order", rockCodes)
	}
}

func TestParseRejectsMalformedEnvelopeAndRecords(t *testing.T) {
	validEmpty := "1\n-1\n2\n-1\n3\n-1\n4\n-1\n5\n-1\n6\n-1\n0\n"
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "wrong section", input: strings.Replace(validEmpty, "1\n", "2\n", 1), want: "expected section 1 header"},
		{name: "missing terminator", input: "1\n", want: "section 1 has no -1 terminator"},
		{name: "bad travel", input: strings.Replace(validEmpty, "3\n-1", "3\n1 2\n-1", 1), want: "travel record requires"},
		{name: "bad vocabulary", input: strings.Replace(validEmpty, "4\n-1", "4\n2001 TAKE\n-1", 1), want: "tab-separated vocabulary"},
		{name: "content after end", input: validEmpty + "EXTRA\n", want: "unexpected content after final 0"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Parse(strings.NewReader(test.input))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Parse error = %v, want containing %q", err, test.want)
			}
		})
	}
}

func TestParseMinimalEnvelope(t *testing.T) {
	const input = "1\n-1\n2\n-1\n3\n-1\n4\n-1\n5\n-1\n6\n-1\n0\n"
	doc, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got := string(doc.Bytes()); got != input {
		t.Fatalf("Bytes = %q, want %q", got, input)
	}
}

func parseOriginalForTest(t *testing.T) *Document {
	t.Helper()
	file, err := os.Open(filepath.Join("..", "..", "original", "advdat.77-03-11"))
	if err != nil {
		t.Fatalf("open original data: %v", err)
	}
	defer file.Close()

	doc, err := Parse(file)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return doc
}

func assertLength(t *testing.T, name string, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %d, want %d", name, got, want)
	}
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
