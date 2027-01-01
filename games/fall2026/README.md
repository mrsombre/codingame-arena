# TryAngle Catch — Fall Challenge 2026

https://www.codingame.com/multiplayer/bot-programming/tryangle-catch

---

Source: https://github.com/eulerscheZahl/TryAngle-Catch

Community game by eulerscheZahl (not under the `CodinGame/` GitHub org).
Imported as a subtree at `source/FallChallenge2026-TryAngleCatch/` from
upstream commit `b6913124` (2022-05-04).

Notes on the upstream source:

- The game is from 2021 and depends on game engine SDK `4.1.6` through Maven.
- The referee seeds `java.util.Random` directly with the match seed. It does
  not use the SHA1PRNG generator of the SDK.
- One decision turn of the players takes several referee frames, see
  [trace.md](trace.md). The `turns` value of `arena run` counts frames, the
  `rounds` metric counts decision turns.
