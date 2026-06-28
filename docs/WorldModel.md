# World model

## Locations

The long-description section defines numbered locations 1-79, with no long
description for room 26. The main geographic groups inferred from the supplied
text are:

| Rooms | Region |
| --- | --- |
| 1-8 | Road, building, forest, stream, slit, and outside of grate |
| 9-14 | Below grate, cobble crawl, debris room, canyon, bird chamber, top of pit |
| 15-19 | Hall of Mists, fissure, gold room, Hall of the Mountain King |
| 20-25 | Failure/barrier descriptions used as special destinations |
| 27-32 | West fissure bank, side chambers, and snake/fissure barriers |
| 33-41 | Y2, rock jumble, pit window, dirty passage, pits, and Hall of Mists crawls |
| 42-58 | Twisty maze and dead ends |
| 59-64 | Parallel crawl, long hall, crossover, complex junction |
| 65-68 | Bedquilt, Swiss Cheese Room, Twopit Room, Slab Room |
| 69-78 | Secret canyons, low rooms, crawls, and dead ends |
| 79 | Sewer-pipe/door warning location |

Only 27 rooms have short descriptions (data lines 154-180). Other locations
always fall back to their long description. Long text normally reappears every
fifth command-cycle entry for a room.

## Travel representation

Each travel row contains:

```text
source-room    destination    accepted-movement-code...
```

The loader expands each accepted movement code into a packed entry:

```text
destination * 1024 + movement-code
```

`KEY(room)` points to the first entry, and a negative final entry marks the end
of that source room's list (`advf4`, lines 82-97 and 254-266). Movement code 1
is an unconditional/wildcard entry. The first matching travel entry wins.

Destinations 300-313 are control nodes rather than rooms:

| Destination | Inferred behavior |
| ---: | --- |
| 300 | Randomly choose forest room 5 or 6 |
| 301 | Enter through the surface grate only when open |
| 302 | Leave through the below-ground grate only when open |
| 303 | Descending with the nugget leads to broken-neck room 20; otherwise room 15 |
| 304 | Climbing with the nugget leads to “dome unclimbable” room 22; otherwise room 14 |
| 305 | `PAUSE 'GAME IS OVER'`, then reset path |
| 306 | Cross fissure only when bridge property is set |
| 307-309 | Routes blocked while the snake property is zero |
| 310 | Resolve travel toward the grate/depression according to grate state |
| 311-313 | Random Bedquilt/Swiss Cheese routing |

Destination 314 is present for one Swiss Cheese Room route but lacks a dispatch
arm in this snapshot; its behavior is unresolved.

`BACK` is not reverse-edge lookup. It swaps the present destination with
`LOLD`, so it depends on the immediately recorded preceding location.

## Objects and initial placement

The initial tables are at source lines 29-31. `Fixed=1` prevents taking.

| ID | Object/representation | Initial room | Fixed |
| ---: | --- | ---: | ---: |
| 1 | Keys | 3, building | 0 |
| 2 | Brass lamp | 3, building | 0 |
| 3 | Surface grate | 8 | 1 |
| 4 | Wicker cage | 10 | 0 |
| 5 | Black rod | 11 | 0 |
| 6 | Downward stone steps | 14 | 1 |
| 7 | Bird | 13 | 0 |
| 8 | Below-ground grate | 9 | 1 |
| 9 | Upward stone steps | 15 | 1 |
| 10 | Gold nugget | 18 | 0 |
| 11 | Snake | 19 | 1 |
| 12 | Fissure | 17 | 1 |
| 13 | Diamonds | 27 | 0 |
| 14 | Silver bars | 28 | 0 |
| 15 | Jewelry | 29 | 0 |
| 16 | Coins | 30 | 0 |
| 17 | Dwarf representation | absent initially | 0 |
| 18 | Knife/rock/weapon representation | absent initially | 0 |
| 19 | Food | 3, building | 0 |
| 20 | Bottle of water | 3, building | 0 |

Object 21, the axe, is inserted into the current room when dwarves activate.
Vocabulary names objects 22 (another knife) and 23 (chest/treasure), but this
source does not initialize or place them.

## Object states

`PROP(object)` selects object text/state. Identified transitions are:

- Grate: `0` locked, `1` open; both physical grate objects 3 and 8 change.
- Lamp: `0` off, `1` on.
- Snake: `0` blocks routes, `1` driven away after the bird is dropped in room
  19.
- Fissure: `0` no bridge, `1` crystal bridge after `STRIKE FISSURE`.
- Food: `0` present/edible, `1` eaten.
- Water: `0` bottle of water, `1` empty bottle/poured water.

The nugget, diamonds, silver, jewelry, and coins are ordinary portable objects;
the source contains no score or treasure-deposit logic.

## Inventory behavior

An object is carried when `IPLACE(object)=-1`. There is no separate inventory
container and no capacity limit. Room contents are singly linked through
`IOBJ(room)` and `ICHAIN(object)`.

Taking removes an object from its room chain. Dropping inserts it at the head
of the current room chain. Fixed objects cannot be taken. The bird can be taken
only when the rod is not carried and the cage is carried or in the room. The
source tracks the bird and cage as separate carried objects rather than an
explicit containment model.

## Light and darkness

Rooms 1-10 are initialized with odd `COND` values and are naturally lit.
Elsewhere, light requires the lamp to be in the room or carried and
`PROP(lamp)=1` (`advf4`, lines 120-136 and 361-366).

When dark, message 16 warns of a likely fall. A movement attempt has a
25-percent chance to print the fatal-fall message and execute `PAUSE` (lines
474-479). The source then proceeds to object-list traversal even after setting
darkness, so assumptions about what can be “seen” should be tested against the
original runtime rather than modernized.

Rooms with `COND=2` are 16, 20-26, 31, 32, and 79. They bypass ordinary input
and immediately enter travel processing; these largely act as barrier,
failure, or explanatory nodes.

## Key relationships and special transitions

- The building at room 3 contains keys, lamp, food, and water.
- The surface route reaches the depression/grate at room 8; its underground
  face is room 9. Objects 3 and 8 are synchronized representations.
- The cage is in room 10, rod in room 11, and bird in room 13.
- The pit connects room 14 to the Hall of Mists at room 15. Carrying the nugget
  changes both descent and ascent outcomes.
- The fissure separates rooms 17 and 27. Striking object 12 creates the bridge.
- The snake in room 19 blocks routes to rooms 28-30 until the bird is dropped
  there.
- Dwarves activate only after the player has reached room 15 and a later random
  activation check succeeds.
- `XYZZY` connects the building/debris-room area according to the explicit
  travel records; `PLUGH` appears as both a movement token and a random voice
  message at Y2.

## Unresolved model details

- The intended March 11 outcome of special destination 314.
- Exact post-`PAUSE` state after deaths and the special game-over route.
- Whether all uninitialized arrays were guaranteed to begin at zero on the
  intended system.
- Exact random sequence and dwarf timing without the original runtime.
- Whether alternate bird/object-state text can be reached through behavior not
  visible in this recovered pair.
