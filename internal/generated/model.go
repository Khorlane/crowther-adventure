package generated

// TextLine is one physical source line from a description or message section.
type TextLine struct {
	ID         int
	Text       string
	SourceLine int
}

// TravelRecord preserves one source travel record without interpreting it.
type TravelRecord struct {
	SourceRoom    int
	Destination   int
	MovementCodes []int
	SourceLine    int
}

// VocabularyRecord preserves one numeric vocabulary entry and A5 token.
type VocabularyRecord struct {
	Code       int
	Token      string
	SourceLine int
}

// SectionExtent identifies the physical source range of a data section.
type SectionExtent struct {
	Kind           int
	HeaderLine     int
	FirstDataLine  int
	LastDataLine   int
	TerminatorLine int
}
