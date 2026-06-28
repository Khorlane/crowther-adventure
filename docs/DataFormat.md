# Original data format

`original/advdat.77-03-11` is a line-oriented file consumed by the loader at
`original/advf4.77-03-11`, lines 34-104. This document describes storage only;
gameplay interpretation belongs elsewhere.

## Envelope

The file contains six sections in fixed order. A line containing the section
number starts each section, a record whose first field is `-1` terminates it,
and a final line containing `0` ends the file.

| Section | Content | Physical data lines |
| ---: | --- | ---: |
| 1 | Long location descriptions | 150 |
| 2 | Short location descriptions | 27 |
| 3 | Travel records | 195 |
| 4 | Vocabulary | 193 |
| 5 | Object descriptions and states | 23 |
| 6 | General messages | 132 |

The file has 733 physical lines. Section 1 contains one blank physical line,
which is preserved but is not a typed text record. Its terminator is `-1` with
the trailing text `END`; the loader treats the negative first field as the
terminator.

## Text sections: 1, 2, 5, and 6

Text records are tab-separated:

```text
numeric-id<TAB>text
```

Repeated IDs continue the same logical description or message. The original
loader stores text in twenty `A5` fields, so spacing and five-character chunks
are behaviorally relevant.

Section 5 IDs also encode object state. IDs at least 100 address alternate
property text. IDs at least 200 are installed for both base and alternate state
by the FORTRAN loader. The archival parser preserves the number without
interpreting that encoding.

## Travel section: 3

Travel records are whitespace-separated integers:

```text
source-room  destination  movement-code [movement-code ...]
```

The loader expands every movement code into a packed value of
`destination * 1024 + movement-code`. It negates the final packed value for
each source-room group as an end marker.

Values are preserved literally. In particular, special destinations above 299,
the movement value `305`, and destination `314` are not corrected or assigned
new meanings by the parser.

## Vocabulary section: 4

Vocabulary records are tab-separated:

```text
numeric-code<TAB>A5-token
```

The thousands digit encodes the broad category used by the FORTRAN:

- `0xxx`: movement/place
- `1xxx`: object
- `2xxx`: action
- `3xxx`: immediate-response word

The parser retains the complete numeric code, exact token, order, and source
line. Duplicate tokens are intentional input evidence because the original
lookup is first-match.

## Parser guarantees

`internal/adventdata`:

- requires sections 1-6 in order and the final `0`
- validates record shapes
- retains every physical line with its original line number
- retains an exact byte copy of the complete input
- creates typed views without assigning gameplay semantics

Generated files retain record ordering, original IDs, and source line numbers.
They are derived artifacts and must not be edited manually.
