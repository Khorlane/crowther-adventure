# FORTRAN IV analysis

## Scope

This document describes `original/advf4.77-03-11` and
`original/advdat.77-03-11`. Line references below refer to those recovered
files. The program is a single main program followed by `SPEAK`, `GETIN`, and
`YES` subroutines (`advf4`, lines 669-727).

## Overall program structure

1. Assign important object numbers and load built-in tables (lines 14-33).
2. Read the six sections of the external file named `TEXT` into arrays
   (lines 34-104).
3. Initialize object placement, room flags, room object chains, and dwarf state
   (lines 115-156).
4. Ask whether instructions are wanted, then enter the location/input loop
   (lines 160-166 and 234-665).
5. Print text through `SPEAK`, decode one or two input words through `GETIN`,
   and ask yes/no questions through `YES`.

There is no score calculation and no ordinary winning condition in this file.
Several `PAUSE` statements represent death or termination-like states, but
their exact interactive effect depends on the original FORTRAN runtime.

## Main game loop

The loop is organized around three closely related room variables:

- `J`: room in which commands are currently processed
- `LOC`: current/source room used for travel lookup
- `L`: proposed or newly reached location
- `LOLD`: preceding location, used by `BACK`

On arrival, the program:

1. Updates dwarf behavior (lines 163-232).
2. Prints a long or short room description (lines 238-246).
3. Sets `LOC`, advances the room abbreviation counter, determines darkness,
   and prints visible object text (lines 358-383).
4. Reads commands until a movement changes `L`, then returns to the arrival
   path (lines 390-510).

`ABB(room)` controls abbreviated descriptions. A room with short text normally
gets its long text when `ABB` is zero and short text otherwise; the counter is
advanced modulo five (lines 238-240 and 358-360). `LOOK`, `EXAMINE`, `TOUCH`,
and `LOOKA` share movement code 57 and force another long description. After
three such requests, message 15 explains the limitation (lines 256 and 321-325).

## Major variables

| Variable | Observed role |
| --- | --- |
| `SETUP` | Guards one-time data loading. Its initial zero value is assumed. |
| `K`, `KTAB`, `ATAB` | Current vocabulary code and vocabulary code/token tables. |
| `JVERB`, `JOBJ` | Pending action and object numbers for a command. |
| `IPLACE` | Object location: room number, `-1` when carried, `0` when absent; other values occur in special cases. |
| `IFIXED` | Nonzero objects cannot be carried. |
| `PROP` | Per-object state, normally selecting state-zero or state-one text. |
| `IOBJ`, `ICHAIN` | Head and next links for each room's object list. |
| `LTEXT`, `STEXT` | First text record for long and short room descriptions. |
| `BTEXT`, `RTEXT` | First text record for object descriptions and general messages. |
| `KEY`, `TRAVEL` | Per-room travel-list start and packed travel entries. |
| `COND` | Room flag: odd means naturally lit; value `2` bypasses normal command input. |
| `ABB` | Per-room description abbreviation counter. |
| `IDARK` | Whether the current command cycle is dark. |
| `DLOC`, `ODLOC`, `DSEEN` | Current/previous dwarf locations and whether each dwarf is tracking the player. |
| `IDWARF` | Dwarf activation/turn counter. |
| `LTRUBL` | Consecutive unrecognized commands since entering the current command cycle. |
| `IWEST`, `IDETAL` | Counts full `WEST` uses and repeated detail requests. |

Named constants assign object IDs: keys 1, lamp 2, grate 3, rod 5, bird 7,
nugget 10, snake 11, food 19, water 20, and axe 21 (lines 16-25).

## Arrays and built-in tables

- `IPLT(1..20)` and `IFIXT(1..20)` define initial placement and fixed status
  (lines 29-31).
- `JSPKT(1..16)` gives the default response message for each action
  (lines 27-28).
- `QUIP(1..9)` maps section-four informational words to messages
  (line 26).
- `DTRAV` is a compact sequence used to advance three dwarves
  (lines 32-33 and 193-206).
- `DEFAULT` is declared but not referenced in this source.

The arrays are larger than the explicitly initialized portions. The program
appears to depend on zero-initialized storage for remaining elements, including
`PROP`, `KEY`, and most of `IPLT`/`IFIXT`. That runtime assumption must be
verified rather than silently generalized.

## External data-file usage

`IFILE(1,'TEXT')` opens the data file (line 40). Its numbered sections are:

| Section | Data lines | Destination |
| --- | ---: | --- |
| 1 | 1-152 | Long room descriptions via `LTEXT` |
| 2 | 153-181 | Short room descriptions via `STEXT` |
| 3 | 182-378 | Travel records via `KEY` and `TRAVEL` |
| 4 | 379-573 | Vocabulary via `KTAB` and `ATAB` |
| 5 | 574-598 | Object/state text via `BTEXT` |
| 6 | 599-732 | General messages via `RTEXT` |
| 0 | 733 | End of input |

Text is stored as linked `LLINE` records. `LLINE(record,1)` points to the next
line, and `LLINE(record,2)` stores the number of five-character chunks to print
(lines 44-65). Exact spacing is therefore part of the source data.

Object text numbers encode state. For example, records `3` and `103` are the
closed and open forms of object 3. Numbers 200 or greater populate both base
and state-one slots, allowing state-independent descriptions (lines 69-76).

## Command parsing flow

`GETIN` reads four `A5` chunks (20 characters), identifies at most two words,
and returns five-character packed tokens (lines 686-713). Vocabulary comparison
is exact against the stored `A5` token. Longer words are consequently represented
by their first five characters in the data (`FOREST` as `FORES`, for example).

The vocabulary number determines category:

| `KTAB / 1000` | Category |
| ---: | --- |
| 0 | movement/place word |
| 1 | object word |
| 2 | action word |
| 3 | immediate informational response |

The program performs a linear first-match lookup (lines 412-419), which matters
for duplicate tokens such as `ROCK`, `STEPS`, `KNIFE`, and `CONTI`.

For a two-word command, the first recognized action or object is retained in
`JVERB` or `JOBJ`, then the second token is processed (lines 421-433). Either
order can therefore work. A lone object prompts “WHAT DO YOU WANT TO DO...”; a
verb without an inferable object prompts “...WHAT?” (lines 457-472 and 500-510).
The program infers an object for `TAKE` only when exactly one room object is
linked and no dwarf is present (lines 457-465).

After three unknown tokens, the program may offer context-sensitive hints for
the bird, snake, or locked grate; otherwise it keeps reading commands
(lines 435-454).

## Movement handling

Each section-three row has a source room, destination, and one or more movement
codes. Loading packs an entry as `destination * 1024 + movement`, and negates
the final entry for a source-room group (lines 82-97). At runtime the program
accepts movement code `1` as a wildcard or looks for the entered code
(lines 254-266).

Destinations below 300 are ordinary rooms. Destinations 300-313 dispatch to
special logic for random forest travel, grate state, carrying the nugget on the
pit steps, fissure/snake barriers, and random cave routes (lines 287-347).
Destination 314 occurs in the data but has no corresponding dispatch target;
see unresolved questions.

`BACK` swaps `L` and `LOLD` (lines 267-270). In darkness, attempting a movement
has a 25 percent chance to print message 23 and execute a death-like `PAUSE`
(lines 474-479). Failure messages vary for compass, relative, and object-based
directions (lines 273-282).

## Object handling

Room contents are linked through `IOBJ(room)` and `ICHAIN(object)`. Taking an
object removes it from the room list and sets `IPLACE=-1`; dropping inserts it
at the head of the current room list (lines 512-559). There is no carrying
capacity check.

Implemented actions are take, drop, lock/unlock, lamp on/off, strike, attack,
eat, drink, rub, and pour. Important special cases include:

- A fixed object cannot be taken (lines 516-518).
- The bird cannot be caught while carrying the rod; the cage must be carried or
  present (lines 519-525).
- Dropping the bird in room 19 drives away the snake by setting `PROP(11)=1`
  (lines 550-555).
- Locking/unlocking changes both grate representations, objects 3 and 8
  (lines 573-587).
- Striking object 12 creates the fissure bridge state (lines 606-610).
- Attacking may kill the bird, kill/miss a dwarf probabilistically, or reject
  other targets (lines 612-635).
- Food and water become consumed/empty through `PROP=1` (lines 637-662).

## Message handling

`SPEAK(message)` follows the `RTEXT`/`LLINE` chain and prints its exact A5
chunks followed by a blank line (lines 669-683). Some dynamically counted dwarf
messages and object-specific prompts are hard-coded `FORMAT` strings instead
of data-file messages.

`YES` recognizes only first-word `NO` or `N` as negative. Every other response
is affirmative (lines 716-726). This affects the opening instructions and all
context hints.

## Special-case logic

- Dwarves activate after reaching room 15 and a later 5-percent random event.
  Three dwarves then follow the compact `DTRAV` schedule, attack, and have a
  10-percent per-attack hit chance (lines 171-232).
- The axe is introduced dynamically during dwarf activation rather than by the
  initial placement table (lines 183-186).
- Room 33 has a 25-percent chance to emit the hollow `PLUGH` voice (line 248).
- The tenth use of the full word `WEST` prints the abbreviation hint; `W` does
  not increment that counter (lines 408-411).
- `ENTER STREAM`/`ENTER WATER` has a dedicated wet-feet response
  (lines 404-407).

## Unresolved questions

1. `GETIN` uses PDP-10 packed-word masks, octal constants, `.XOR.`, and calls a
   `SHIFT` routine not present in this file. Line 703 uses `I` in a shift count
   where the surrounding loop suggests another variable may have been intended.
   Exact original tokenization needs execution evidence or platform research.
2. Travel destination `314` (data line 353) yields dispatch index 15, but the
   computed `GOTO` at source lines 287-290 has only 14 targets. The March 11
   behavior on that route is unresolved.
3. Exact initial values and persistence of implicitly initialized variables
   depend on the original compiler/runtime.
4. `PAUSE` is used for initialization, deaths, and “game over.” Whether and how
   a player could continue depended on the host environment.
5. Object vocabulary includes IDs 22 and 23, but their placement and behavior
   are not initialized here. Several alternate object descriptions also appear
   unreachable under the visible logic.
6. Random-number generator behavior and seeding are external to this source.
