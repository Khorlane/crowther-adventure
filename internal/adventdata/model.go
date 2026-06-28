package adventdata

// SectionKind is the numeric section identifier used by the original data file.
type SectionKind int

const (
	SectionLongDescriptions   SectionKind = 1
	SectionShortDescriptions  SectionKind = 2
	SectionTravel             SectionKind = 3
	SectionVocabulary         SectionKind = 4
	SectionObjectDescriptions SectionKind = 5
	SectionMessages           SectionKind = 6
)

// SourceLine preserves a physical source line and its one-based line number.
type SourceLine struct {
	Number int
	Raw    string
}

// Section records the source extent of one numbered data-file section.
type Section struct {
	Kind       SectionKind
	Header     SourceLine
	Lines      []SourceLine
	Terminator SourceLine
}

// TextLine is one physical line from a description or message section.
// Text retains the exact characters following the record ID separator.
type TextLine struct {
	ID     int
	Text   string
	Source SourceLine
}

// TravelRecord is one source location, destination, and list of accepted
// movement codes from section 3. No gameplay meaning is assigned here.
type TravelRecord struct {
	SourceRoom    int
	Destination   int
	MovementCodes []int
	Source        SourceLine
}

// VocabularyRecord is one numeric vocabulary code and its A5 token.
type VocabularyRecord struct {
	Code   int
	Token  string
	Source SourceLine
}

// Document is a lossless parse of an original Adventure data file.
//
// SourceLines and Bytes preserve the complete input independently of the typed
// views. The typed slices retain source positions and source ordering.
type Document struct {
	Sections           []Section
	SourceLines        []SourceLine
	LongDescriptions   []TextLine
	ShortDescriptions  []TextLine
	Travel             []TravelRecord
	Vocabulary         []VocabularyRecord
	ObjectDescriptions []TextLine
	Messages           []TextLine
	End                SourceLine

	raw []byte
}

// Bytes returns an exact copy of the bytes supplied to Parse.
func (d *Document) Bytes() []byte {
	return append([]byte(nil), d.raw...)
}
