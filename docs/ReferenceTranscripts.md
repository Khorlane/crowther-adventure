# Reference transcripts

Golden transcripts are derived from the recovered FORTRAN IV control flow and
the exact text in `advdat.77-03-11`. They contain program output only; terminal
input echo is not part of the game output.

## Playfic comparison

The Playfic / Inform 7 recreation was inspected as a practical comparison on
June 28, 2026. Its first response includes an Inform title/release banner before
the same startup question. That known wrapper output should be isolated when
comparing transcripts; it does not disqualify subsequent Playfic output as a
practical golden comparison.

Playfic transcripts may be used as expected-output evidence and to identify
scenarios to investigate. Each comparison must still be checked against the
recovered source where possible. If Playfic and the recovered FORTRAN disagree,
the recovered FORTRAN text and control flow are authoritative.

## Current deterministic scenarios

- `smoke`: negative instruction response and initial room
- `startup-no`: negative instruction response and initial room
- `startup-yes`: instructions and initial room
- `surface-building`: movement from room 1 to the building and initial objects
- `unknown-word`: source response selected with an injected deterministic
  random value of zero

The original random-number implementation and seed remain unresolved. Tests
inject random values only to make a specific source branch reproducible; this
does not assert a historical random sequence.

The fixtures use uppercase input, matching the recovered vocabulary and the
input convention assumed by the source. Whether the original PDP-10 input path
performed case conversion remains unresolved; the Go parser does not currently
broaden acceptance by converting lowercase commands.
