# Crowther Adventure Recreation

This project is a behavior-preserving recreation of **Will Crowther's original pre-Woods Adventure** in Go.

The goal is not to modernize the game, expand it, improve the parser, add scoring, or incorporate later Don Woods / Colossal Cave behavior. The goal is to recreate the original game as closely as possible so that, from a player's perspective, this version behaves like the original.

## Project Goal

Reimplement the original FORTRAN IV Adventure in a modern language while preserving:

* original room descriptions
* original command behavior
* original movement rules
* original object behavior
* original parser limitations
* original messages and tone
* original edge cases where practical

This is intended to be a faithful recreation, not a remake.

The Go program is a behavioral emulator rather than a statement-by-statement
FORTRAN translation: its internal design may differ, but player-visible input,
output, state changes, ordering, and edge cases must match the original.

## Source of Truth

The authority for this project is the original FORTRAN IV source code.

A playable modern port, such as the Playfic / Inform 7 version of Crowther's original Adventure, may be used as a practical comparison target for transcripts and gameplay behavior. However, if a port disagrees with the original FORTRAN source, the FORTRAN source wins.

## What This Project Is Not

This project is not:

* a port of the later Don Woods expanded Adventure
* a 350-point Colossal Cave clone
* a modernization of the original game
* a new parser or game engine inspired by Adventure
* an attempt to "fix" old behavior

Unexpected or awkward behavior may be preserved if it reflects the original.

## Development Approach

The project should proceed in stages:

1. Analyze the original FORTRAN IV source.
2. Document the game data, command vocabulary, and main control flow.
3. Build transcript-based tests from known play sessions.
4. Implement the game in Go.
5. Compare the Go implementation against the reference behavior.
6. Resolve discrepancies by checking the FORTRAN source.

## Testing Philosophy

Transcript testing is central to this project.

A command script should be runnable against the Go implementation, producing output that can be compared against expected output from the original behavior or a trusted reference port.

The closer the transcripts match, the closer the recreation is to the goal.

Run all tests, including the smoke transcript comparison, from the project
root:

```sh
go test ./...
```

Transcript tests feed files under `testdata/scripts/` to the same engine entry
point used by the command and compare output byte-for-byte with files under
`testdata/golden/`. The current source-backed scenarios cover startup, initial
surface movement, building contents, and one deterministic unknown-word branch.

Generate typed Go data from the preserved original data file with:

```sh
go generate ./...
```

The generated files under `internal/generated/` are deterministic derived
artifacts. Tests fail if they do not match the original data and generator.

## Implementation Language

The implementation language is **Go**.

Go is a good fit because it provides:

* simple command-line tooling
* clear data structures
* strong testing support
* easy transcript test automation
* readable procedural code

## Preservation Rule

When in doubt, preserve the original behavior.

Do not silently improve, simplify, or reinterpret the game. Any intentional deviation from the original should be documented.

## License

The new Go implementation and project documentation are available under the
[BSD 2-Clause License](LICENSE).

The recovered historical files under `original/` are preserved for study and
behavioral reference. They are not covered by the project's BSD license; see
`original/README.md` for details.
