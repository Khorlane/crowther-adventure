package adventdata

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Parse reads the original numbered Adventure data format. It validates the
// six-section envelope and creates typed, source-positioned views without
// assigning gameplay semantics to the records.
func Parse(r io.Reader) (*Document, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("read Adventure data: %w", err)
	}

	lines, err := scanSourceLines(raw)
	if err != nil {
		return nil, err
	}

	doc := &Document{
		SourceLines: lines,
		raw:         append([]byte(nil), raw...),
	}

	next := 0
	for kind := SectionLongDescriptions; kind <= SectionMessages; kind++ {
		if next >= len(lines) {
			return nil, fmt.Errorf("expected section %d, reached end of file", kind)
		}

		header := lines[next]
		if strings.TrimSpace(header.Raw) != strconv.Itoa(int(kind)) {
			return nil, lineError(header, "expected section %d header", kind)
		}
		next++

		section := Section{Kind: kind, Header: header}
		for {
			if next >= len(lines) {
				return nil, fmt.Errorf("section %d has no -1 terminator", kind)
			}

			line := lines[next]
			next++
			if isTerminator(line.Raw) {
				section.Terminator = line
				break
			}

			section.Lines = append(section.Lines, line)
			if err := doc.parseRecord(kind, line); err != nil {
				return nil, err
			}
		}

		doc.Sections = append(doc.Sections, section)
	}

	if next >= len(lines) {
		return nil, fmt.Errorf("expected final 0 marker, reached end of file")
	}
	doc.End = lines[next]
	if strings.TrimSpace(doc.End.Raw) != "0" {
		return nil, lineError(doc.End, "expected final 0 marker")
	}
	next++

	if next != len(lines) {
		return nil, lineError(lines[next], "unexpected content after final 0 marker")
	}

	return doc, nil
}

func scanSourceLines(raw []byte) ([]SourceLine, error) {
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	lines := make([]SourceLine, 0, 733)
	for scanner.Scan() {
		lines = append(lines, SourceLine{Number: len(lines) + 1, Raw: scanner.Text()})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan Adventure data: %w", err)
	}
	return lines, nil
}

func (d *Document) parseRecord(kind SectionKind, line SourceLine) error {
	switch kind {
	case SectionLongDescriptions, SectionShortDescriptions,
		SectionObjectDescriptions, SectionMessages:
		record, ok, err := parseTextLine(line)
		if err != nil {
			return err
		}
		if !ok {
			return nil // Preserve blank physical lines without inventing a record.
		}

		switch kind {
		case SectionLongDescriptions:
			d.LongDescriptions = append(d.LongDescriptions, record)
		case SectionShortDescriptions:
			d.ShortDescriptions = append(d.ShortDescriptions, record)
		case SectionObjectDescriptions:
			d.ObjectDescriptions = append(d.ObjectDescriptions, record)
		case SectionMessages:
			d.Messages = append(d.Messages, record)
		}
		return nil

	case SectionTravel:
		record, err := parseTravelRecord(line)
		if err != nil {
			return err
		}
		d.Travel = append(d.Travel, record)
		return nil

	case SectionVocabulary:
		record, err := parseVocabularyRecord(line)
		if err != nil {
			return err
		}
		d.Vocabulary = append(d.Vocabulary, record)
		return nil

	default:
		return lineError(line, "unsupported section %d", kind)
	}
}

func parseTextLine(line SourceLine) (TextLine, bool, error) {
	if line.Raw == "" {
		return TextLine{}, false, nil
	}

	separator := strings.IndexByte(line.Raw, '\t')
	if separator < 1 {
		return TextLine{}, false, lineError(line, "expected tab-separated text record")
	}

	id, err := strconv.Atoi(strings.TrimSpace(line.Raw[:separator]))
	if err != nil {
		return TextLine{}, false, lineError(line, "invalid text record ID: %v", err)
	}
	return TextLine{ID: id, Text: line.Raw[separator+1:], Source: line}, true, nil
}

func parseTravelRecord(line SourceLine) (TravelRecord, error) {
	fields := strings.Fields(line.Raw)
	if len(fields) < 3 {
		return TravelRecord{}, lineError(line, "travel record requires source, destination, and movement code")
	}

	values, err := parseIntegerFields(line, fields)
	if err != nil {
		return TravelRecord{}, err
	}
	return TravelRecord{
		SourceRoom:    values[0],
		Destination:   values[1],
		MovementCodes: append([]int(nil), values[2:]...),
		Source:        line,
	}, nil
}

func parseVocabularyRecord(line SourceLine) (VocabularyRecord, error) {
	separator := strings.IndexByte(line.Raw, '\t')
	if separator < 1 {
		return VocabularyRecord{}, lineError(line, "expected tab-separated vocabulary record")
	}

	code, err := strconv.Atoi(strings.TrimSpace(line.Raw[:separator]))
	if err != nil {
		return VocabularyRecord{}, lineError(line, "invalid vocabulary code: %v", err)
	}
	token := line.Raw[separator+1:]
	if token == "" || strings.ContainsAny(token, "\t ") {
		return VocabularyRecord{}, lineError(line, "invalid vocabulary token %q", token)
	}
	return VocabularyRecord{Code: code, Token: token, Source: line}, nil
}

func parseIntegerFields(line SourceLine, fields []string) ([]int, error) {
	values := make([]int, len(fields))
	for i, field := range fields {
		value, err := strconv.Atoi(field)
		if err != nil {
			return nil, lineError(line, "invalid integer %q: %v", field, err)
		}
		values[i] = value
	}
	return values, nil
}

func isTerminator(raw string) bool {
	fields := strings.Fields(raw)
	return len(fields) > 0 && fields[0] == "-1"
}

func lineError(line SourceLine, format string, args ...any) error {
	return fmt.Errorf("line %d: %s", line.Number, fmt.Sprintf(format, args...))
}
