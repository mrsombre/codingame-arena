# Fall Challenge 2026 — TryAngle Catch

Two players move units between houses, capture triangles of houses and use
the triangles for actions. The rules come from the upstream statement. Where
the statement and the Java source disagree, this document follows the source,
see [Differences from the statement](#differences-from-the-statement).

## Goal

Get more points than the opponent. Each triangle that you own gives 1 point
per turn.

## Leagues

| `--league` | League on CodinGame | New commands              |
| ---------: | ------------------- | ------------------------- |
|        `1` | Wood 2              | `MOVE`, `SPAWN`           |
|        `2` | Wood 1              | `ATTACK`                  |
|        `3` | Bronze              | `ADD_PATH`, `REMOVE_PATH` |
|        `4` | Silver and higher   | none (default)            |

In leagues 1 and 2 the list of possible new paths is always empty.

## Map

- The map has at most `50` houses. Each house has an id and a position:
  `80 <= x < 1840`, `70 <= y < 890`.
- Houses `2k` and `2k + 1` are mirror images through the center of the map.
  The start map is symmetric: paths and units mirror too.
- The distance between two houses is at least `140`.
- A path connects two houses. It is at most `400` long and does not cross
  another path.
- A start map has at least `20` triangles. It stays connected after the
  removal of any one house.
- Player 0 starts with 1 unit on each of the 3 houses with the lowest `x`.
  Player 1 starts on the mirror houses.

## Houses

A player owns a house when one of these is true. The first rule has priority:

1. The player has more units than the opponent on **each** neighbor house.
2. The player has more units than the opponent on the house.

A unit is surrounded when the opponent has more units than its player on each
neighbor house. Surrounded units die. A house without paths cannot be
surrounded.

## Triangles

A triangle is three houses that are all connected with each other, with no
other house inside.

- **Capture.** A player captures a triangle when the player owns all three
  corners and is allowed to capture it. At the start, both players are allowed
  to capture each triangle.
- **Ownership.** The owner keeps the triangle without units on it, until the
  owner uses it or the opponent captures it.
- **Use.** An action uses a triangle and makes it neutral. The player can
  capture it again after one of these events:
  - at the end of a turn, the player has no units on its three corners;
  - the opponent captures it.
- **Condition.** The player must own the triangle since the end of the
  previous turn. Each triangle can be used once per turn.
- **Cost.** `ATTACK`, `ADD_PATH` and `REMOVE_PATH` cost 1 unit on each corner.
  `SPAWN` is free. A unit that moved or spawned this turn cannot pay.

When a path change destroys a triangle, its owner and its capture rights are
lost.

## Commands

Print one line with commands separated by `;`. Case does not matter.

| Command                | Effect                                                             |
| ---------------------- | ------------------------------------------------------------------ |
| `MOVE from to amount`  | Move units one step along a shortest path to house `to`.           |
| `SPAWN a b c`          | Use triangle `a b c` to add 1 unit on house `a`.                   |
| `ATTACK a b c target`  | Use the triangle to kill all opponent units on house `target`.     |
| `ADD_PATH a b c to`    | Use the triangle to add a path between `a` and `to`.               |
| `REMOVE_PATH a b c to` | Use the triangle to remove the path between `a` and `to`.          |
| `WAIT`                 | Do nothing. An empty line has the same effect.                     |
| `MSG text`             | Show a message, at most 50 characters.                             |

- `MOVE`: when fewer units are available than `amount`, all available units
  move. Units move one time per turn. When several neighbors are on a shortest
  path, the neighbor with the lowest id is used. Without a path, the units stay.
- `ATTACK`: `target` must be a neighbor of at least one corner. Own units on
  the target survive.
- `ADD_PATH`: the new path must be at most `400` long and must not cross a path.
- `REMOVE_PATH`: `to` must not be a corner of the used triangle.

The drawing commands `LINE x1 y1 x2 y2`, `RECT x y w h`, `CIRCLE x y r` and
`TEXT x y message` have no effect on the game.

### Invalid commands

- An unknown command, a wrong number of arguments or a number outside the
  32-bit range ends the match: the player loses with score `-1`.
- A command that breaks a game rule is rejected and the match continues. The
  check runs when the command is read, before any action of the turn. So a
  `MOVE` of a unit that is not there yet is rejected.

## Order of a turn

1. Attacks.
2. Moves.
3. Spawns.
4. Path additions.
5. Path removals.
6. Surrounded units die, for both players at the same time.
7. Triangles are captured.
8. Each owned triangle gives 1 point.

Attacks, path additions and path removals run in rounds: in each round, each
player does the next valid action of this type. Both actions of a round are
checked before the first one is applied. So two attacks of the same round
always both work, but an attack can cancel a later attack.

When both players add a path in the same round, the shorter path goes first.
The longer path fails when it crosses the new path, and its triangle is not
used.

## End of the match

The match ends after `200` turns. The player with more points wins.

At the start of each turn, a player loses with score `-1` when one of these is
true:

- The player has no units and no triangles.
- The player has one unit, no triangles and fewer points than the opponent.
- The opponent owns at least 80% of all triangles.

A player also loses with score `-1` after a timeout or an unknown command.

Only the first group of actions of turn 200 is applied, and it gives no points.

## Input

First turn only:

```
houseCount
houseId houseX houseY          (houseCount lines)
```

Each turn:

```
myScore opponentScore
houseId myUnits opponentUnits  (houseCount lines)
pathCount
house1 house2                  (pathCount lines)
triangleCount
house1 house2 house3 owner meCanCapture opponentCanCapture   (triangleCount lines)
linkableCount
house1 house2                  (linkableCount lines)
```

- `owner`: `-1` neutral, `0` you, `1` the opponent.
- `meCanCapture`, `opponentCanCapture`: `1` when the player is allowed to
  capture the triangle, else `0`.
- The linkable list has all paths that can be added now.

## Limits

- Response time: 1000 ms for the first turn, 50 ms for the other turns.

## Differences from the statement

- The statement gives a house to a player that owns all neighbor houses. The
  source compares only the units on the neighbor houses. The same is true for
  surrounded units.
- The statement does not list the loss with one unit, no triangles and fewer
  points.
- The statement does not say that the last turn gives no points.
- On CodinGame, `ADD_PATH` with an unknown house id stops the referee with an
  exception. The arena rejects the command as invalid.
