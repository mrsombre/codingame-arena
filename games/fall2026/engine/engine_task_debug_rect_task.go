// Package engine
// Source: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/debug/RectTask.java
package engine

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/debug/RectTask.java:10-10

public static final Pattern pattern = Pattern.compile("^\\s*(?<action>RECT)\\s+(?<x>-?\\d+)\\s+(?<y>-?\\d+)\\s+(?<w>-?\\d+)\\s+(?<h>-?\\d+)\\s*$", Pattern.CASE_INSENSITIVE);
*/

var rectPattern = commandPattern("RECT", signedArg, signedArg, signedArg, signedArg)
