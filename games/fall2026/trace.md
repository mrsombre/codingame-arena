# Fall Challenge 2026 — Trace format

This document describes the fall2026 parts of the arena trace format. The
common parts are documented in [docs/trace.md](../../docs/trace.md).

## Identity

| Field        | Value                                                |
| ------------ | ---------------------------------------------------- |
| `puzzleId`   | `701`                                                |
| `puzzleName` | `fall2026`                                           |
| Turn model   | `PhaseTurnModel`, with support for blank answers     |

## Frames and rounds

One trace turn is one frame of the Java referee. One decision turn (a round)
takes one or more frames:

| `state.phase` | Player output | What happens                                                  |
| ------------- | :-----------: | ------------------------------------------------------------- |
| `DECISION`    | yes           | Players get input and answer. The first action batch runs.    |
| `ACTIONS`     | no            | The next action batch runs.                                   |
| `RESOLVE`     | no            | Surrounded units die or triangles are captured.               |

A batch is all moves, all spawns, or one `ATTACK`, `ADD_PATH` or `REMOVE_PATH`
of each player. `mainTurns` counts the frames with player output, at most
`200`. `turns` is longer: real matches have up to about 500 frames.

When a bot answers with an empty line, a self-play trace has an empty `output`
and `mainTurns` does not count the frame. A trace from a replay has `WAIT`.

## `endReason`

| Value           | Meaning                                                                    |
| --------------- | -------------------------------------------------------------------------- |
| `SCORE`         | 200 rounds are complete.                                                   |
| `SCORE_EARLY`   | A player has one unit, no triangles and fewer points than the opponent.    |
| `ELIMINATED`    | A player has no units and no triangles, or the opponent owns 80% of them.  |
| `TIMEOUT_START` | A player did not answer on the first turn.                                 |
| `TIMEOUT`       | A player did not answer on a later turn.                                   |
| `INVALID`       | A player sent an unknown command, or the bot process stopped.              |

`finalScores` has `-1` for the player that lost before round 200. `scores`
keeps the points from triangles. `disqualified` is set only for `TIMEOUT`,
`TIMEOUT_START` and `INVALID`.

## `setup` and `gameInput`

`setup` has the lines of the first input, and `gameInput` has the lines of
each turn from the view of player 0. See the Input section of
[rules.md](rules.md). `gameInput` is present only in `DECISION` frames.

## `state`

The board before the actions of the frame. Arrays have one value per player.

| Field       | Type     | Description                           |
| ----------- | -------- | ------------------------------------- |
| `phase`     | string   | See [Frames and rounds](#frames-and-rounds). |
| `round`     | int      | Number of the decision turn, from `1`. |
| `units`     | `[2]int` | Units on the map.                     |
| `houses`    | `[2]int` | Owned houses.                         |
| `triangles` | `[2]int` | Owned triangles.                      |

In a `RESOLVE` frame, `state` is the board after the frame.

## Events (`traces[player]`)

Each event is in the list of the player that caused it. Triangles are house
ids in ascending order.

| Type          | Data                         | Description                                          |
| ------------- | ---------------------------- | ---------------------------------------------------- |
| `MOVE`        | `from`, `to`, `target`, `amount` | Units moved one step to `to`. `target` is the house from the command. |
| `SPAWN`       | `house`, `triangle`          | A unit spawned on `house`.                           |
| `ATTACK`      | `triangle`, `target`, `killed` | `killed` opponent units died on `target`.          |
| `ADD_PATH`    | `triangle`, `from`, `to`     | A path was added.                                    |
| `REMOVE_PATH` | `triangle`, `from`, `to`     | A path was removed.                                  |
| `SURROUND`    | `house`, `killed`            | `killed` surrounded opponent units died on `house`.  |
| `CAPTURE`     | `triangle`                   | The player captured the triangle.                    |
| `WAIT`        | none                         | The player sent `WAIT`.                              |
| `MSG`         | `text`                       | The player sent a message.                           |
| `FAILED`      | `code`, `reason`             | A command was rejected and the match continued.      |

`code` in `FAILED`: `2` not available in the league, `3` invalid house,
`4` invalid triangle, `5` cannot be applied, `6` path cannot be added,
`7` amount is not positive, `8` target is not next to the triangle.

A command that was valid when it was read can become invalid before its batch
runs. It is then dropped without an event.
