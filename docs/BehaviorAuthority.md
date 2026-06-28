# Behavior authority

The recovered March 11, 1977 FORTRAN IV source and data in `original/` are the
authority for this recreation.

When evidence disagrees, use this order of precedence:

1. Observable behavior encoded by the original FORTRAN IV program.
2. Records and text in the original data file.
3. Reproducible transcripts from the original program.
4. Modern ports and reconstructions.
5. Documentation and recollection.

The parser and generator must preserve original identifiers, ordering, text,
and awkward encodings wherever they can affect behavior. The initial Go model
should reflect what the FORTRAN does, even when that model is inconvenient or
unidiomatic.

Refactoring is permitted only after transcript tests establish equivalent
behavior. Intentional deviations must be recorded in `docs/Deviations.md`.
