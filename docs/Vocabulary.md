# Vocabulary

Section 4 of `advdat.77-03-11` (lines 379-573) contains the vocabulary. Tokens
are stored and compared as five-character `A5` values; the tables below retain
their source spelling. The numeric category is decoded in `advf4.77-03-11`,
lines 412-426.

## Movement and place words

| Code | Recognized tokens |
| ---: | --- |
| 2 | `ROAD` |
| 3 | `ENTER`, `DOOR`, `GATE` |
| 4 | `UPSTR` |
| 5 | `DOWNS` |
| 6 | `FORES` |
| 7 | `FORWA`, `CONTI`, `ONWAR` |
| 8 | `BACK`, `RETUR`, `RETRE` |
| 9 | `VALLE` |
| 10 | `STAIR` |
| 11 | `OUT`, `OUTSI`, `EXIT`, `LEAVE` |
| 12 | `BUILD`, `BLD`, `HOUSE` |
| 13 | `GULLY` |
| 14 | `STREA` |
| 15 | `ROCK` |
| 16 | `BED` |
| 17 | `CRAWL` |
| 18 | `COBBL` |
| 19 | `INWAR`, `INSID`, `IN` |
| 20 | `SURFA` |
| 21 | `NULL`, `NOWHE` |
| 22 | `DARK` |
| 23 | `PASSA` |
| 24 | `LOW` |
| 25 | `CANYO` |
| 26 | `AWKWA` |
| 29 | `UPWAR`, `UP`, `U`, `ABOVE` |
| 30 | `D`, `DOWNW`, `DOWN` |
| 31 | `PIT` |
| 32 | `OUTDO` |
| 33 | `CRACK` |
| 34 | `STEPS` |
| 35 | `DOME` |
| 36 | `LEFT` |
| 37 | `RIGHT` |
| 38 | `HALL` |
| 39 | `JUMP` |
| 40 | `MAGIC` |
| 41 | `OVER` |
| 42 | `ACROS` |
| 43 | `EAST`, `E` |
| 44 | `WEST`, `W` |
| 45 | `NORTH`, `N` |
| 46 | `SOUTH`, `S` |
| 47 | `SLIT` |
| 48 | `XYZZY` |
| 49 | `DEPRE` |
| 50 | `ENTRA` |
| 51 | `DEBRI` |
| 52 | `HOLE` |
| 53 | `WALL` |
| 54 | `BROKE` |
| 55 | `Y2` |
| 56 | `CLIMB` |
| 57 | `LOOK`, `EXAMI`, `TOUCH`, `LOOKA` |
| 58 | `FLOOR` |
| 59 | `ROOM` |
| 60 | `NE` |
| 61 | `SLAB`, `SLABR` |
| 62 | `SE` |
| 63 | `SW` |
| 64 | `NW` |
| 65 | `PLUGH` |
| 66 | `SECRE` |
| 67 | `CAVE` |
| 68 | `TURN` |
| 69 | `CROSS` |
| 70 | `BEDQU` |

Movement codes 1, 27, and 28 have no vocabulary entry. Code 1 is used internally
as a wildcard travel condition.

## Object words

| Object ID | Recognized tokens |
| ---: | --- |
| 1 | `KEYS`, `KEY` |
| 2 | `LAMP`, `HEADL` |
| 3 | `GRATE` |
| 4 | `CAGE` |
| 5 | `ROD` |
| 6 | `STEPS` |
| 7 | `BIRD` |
| 10 | `NUGGE`, `GOLD` |
| 11 | `SNAKE` |
| 12 | `FISSU` |
| 13 | `DIAMO` |
| 14 | `SILVE`, `BARS` |
| 15 | `JEWEL` |
| 16 | `COINS` |
| 17 | `DWARV`, `DWARF` |
| 18 | `KNIFE`, `KNIVE`, `ROCK`, `WEAPO`, `BOULD` |
| 19 | `FOOD`, `RATIO` |
| 20 | `WATER`, `BOTTL` |
| 21 | `AXE` |
| 22 | `KNIFE` |
| 23 | `CHEST`, `BOX`, `TREAS` |

IDs 8 and 9 are physical alternate grate/steps representations but have no
direct vocabulary entries. IDs 22 and 23 are named but are not initialized by
the visible March 11 game logic.

## Action words

| Action | Recognized tokens | Implemented meaning |
| ---: | --- | --- |
| 1 | `TAKE`, `CARRY`, `KEEP`, `PICKU`, `PICK`, `WEAR`, `CATCH`, `STEAL`, `CAPTU`, `FIND`, `WHERE`, `GET` | Take/carry |
| 2 | `RELEA`, `FREE`, `DISCA`, `DROP`, `DUMP` | Drop |
| 3 | `DUMMY` | Routes to the unknown-word path |
| 4 | `UNLOC`, `OPEN`, `LIFT` | Unlock/open |
| 5 | `NOTHI`, `HOLD` | Acknowledge with `OK` |
| 6 | `LOCK`, `CLOSE` | Lock/close |
| 7 | `LIGHT`, `ON` | Turn lamp on |
| 8 | `EXTIN`, `OFF` | Turn lamp off |
| 9 | `STRIK` | Strike fissure/bridge object |
| 10 | `CALM`, `WAVE`, `SHAKE`, `SING`, `CLEAV` | Default “nothing happens” response |
| 11 | `WALK`, `RUN`, `TRAVE`, `GO`, `PROCE`, `CONTI`, `EXPLO`, `GOTO`, `FOLLO` | Prompts `WHERE?` unless paired with movement handled first |
| 12 | `ATTAC`, `KILL`, `STAB`, `FIGHT`, `HIT` | Attack |
| 13 | `POUR` | Pour |
| 14 | `EAT` | Eat |
| 15 | `DRINK` | Drink |
| 16 | `RUB` | Rub |

The “implemented meaning” column summarizes the dispatch at source lines
421-426 and 512-662; it does not broaden the accepted vocabulary.

## Immediate-response words

These category-three tokens immediately print a fixed message through the
`QUIP` table (source lines 26 and 394-398).

| Code | Tokens | Response topic |
| ---: | --- | --- |
| 1 | `OPENS` | Old worn-out magic word |
| 2 | `HELP`, `?`, `WHAT` | Vocabulary and play instructions |
| 3 | `TREE` | Forest trees |
| 4 | `DIG`, `EXCIV` | Digging/shovel |
| 5 | `BLAST` | Dynamite required |
| 6 | `LOST` | Confusion |
| 7 | `MIST` | Definition of mist |
| 8 | `THROW` | Use `DROP` or `ATTACK` |
| 9 | `FUCK` | `WATCH IT!` |

## Ambiguities and first-match effects

Vocabulary lookup stops at the first matching token:

- `ROCK` resolves to movement code 15 before object 18.
- `STEPS` resolves to movement code 34 before object 6.
- `CONTI` resolves to movement code 7 before action 11.
- The first `KNIFE` resolves to object 18; the later object-22 entry is not
  reached by the linear search.

Exact handling of spacing and two-word boundaries remains tied to the
machine-specific `GETIN` routine; see `FORTRAN_Analysis.md`.
