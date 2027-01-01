// Package engine
// Source: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/debug/CircleTask.java
package engine

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/debug/CircleTask.java:10-10

public static final Pattern pattern = Pattern.compile("^\\s*(?<action>CIRCLE)\\s+(?<x>-?\\d+)\\s+(?<y>-?\\d+)\\s+(?<r>-?\\d+)\\s*$", Pattern.CASE_INSENSITIVE);
*/

var circlePattern = commandPattern("CIRCLE", signedArg, signedArg, signedArg)
