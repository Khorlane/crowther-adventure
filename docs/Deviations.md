# Deviation log

No intentional deviations are approved.

The Go recreation must preserve the behavior of the recovered March 11, 1977
FORTRAN IV source and data. Apparent defects, awkward parser behavior, and
uncertain platform-dependent behavior are not authorization to change the game.

Any proposed deviation must be added here before implementation with:

- the source behavior and supporting line references
- the proposed behavior
- the reason a faithful implementation is not practical
- the observable effect on players or transcripts
- explicit approval status

## Provisional compatibility gaps

### Random-number source

- **Source behavior:** `RAN(QZ)` is external to the recovered source; its
  implementation and seed are unknown.
- **Current behavior:** the command-line adapter temporarily supplies Go's
  `math/rand/v2.Float64`. Tests inject explicit values when selecting a random
  branch.
- **Observable effect:** random sequences cannot yet match the original host.
- **Status:** unresolved and not approved as a final deviation.
