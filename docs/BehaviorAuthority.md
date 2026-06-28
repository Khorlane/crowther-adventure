# Behavior authority

## Authoritative material

The behavioral authority for this recreation is the recovered March 11, 1977
pair in `original/`:

- `advf4.77-03-11`: FORTRAN IV program logic and built-in tables
- `advdat.77-03-11`: descriptions, travel records, vocabulary, objects, and
  messages

When evidence disagrees, use this order of precedence:

1. Observable behavior encoded by the original FORTRAN IV program.
2. Records and exact text in the original data file.
3. Reproducible transcripts from the original program in its intended
   environment.
4. Modern ports and reconstructions.
5. Secondary documentation or recollection.

The source wins even when its behavior appears accidental, awkward, or buggy.
Unclear behavior must be recorded as unresolved rather than guessed.

## Comparison implementations

The [Playfic / Inform 7 recreation](https://playfic.com/games/mgscox/adventure)
may be used to obtain practical comparison transcripts and to identify cases
requiring investigation. It is not an authority. If it conflicts with the
recovered FORTRAN, the FORTRAN wins.

Don Woods's March 23 and March 31 edits, the later 350-point game, and all
other expanded Adventure versions are out of scope. They may provide historical
context but must not supply behavior to this recreation.

## Preservation rules

- Preserve source identifiers, record order, five-character vocabulary tokens,
  text, and numerical encodings wherever they can affect behavior.
- Do not modernize the parser or accept words the original does not accept.
- Do not add scoring, a winning condition, later rooms, objects, puzzles, or
  messages.
- First model what the FORTRAN does. Refactor only behind transcript tests that
  demonstrate equivalent behavior.
- Record every intentional difference in `Deviations.md`, including its reason,
  observable effect, and approval status.

## Behavioral compatibility model

This project is a behavioral emulator, not a statement-by-statement translation
of the FORTRAN. Its compatibility boundary is what a player can observe:
accepted input, emitted text, state changes, ordering, randomness, prompts, and
edge cases must match the original program.

Internal Go structures and control flow may differ from the FORTRAN when that
difference cannot affect observable behavior. Idiomatic Go is appropriate at
the system edges, such as stream handling and test infrastructure. The central
state machine should remain shaped by the original behavior until equivalence
is established.

Original room, object, action, and message numbers must remain available in the
compatibility model so every behavior can be traced back to the source. Friendly
Go names may supplement those identifiers but must not obscure or renumber them.

Unit tests establish that individual mechanics implement the source correctly.
Golden transcript tests establish the stronger compatibility promise that a
command sequence produces the same player-visible session. A runnable port such
as Playfic can suggest comparison cases, but it cannot override the FORTRAN.

When behavior depends on the PDP-10 environment, FORTRAN runtime, packed-word
operations, or random-number implementation, research or execution evidence is
required. Until then, record the behavior as unresolved rather than substituting
a modern or convenient interpretation.
