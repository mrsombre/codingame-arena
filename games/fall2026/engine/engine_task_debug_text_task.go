// Package engine
// Source: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/debug/TextTask.java
package engine

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/debug/TextTask.java:10-10

public static final Pattern pattern = Pattern.compile("^\\s*(?<action>TEXT)\\s+(?<x>-?\\d+)\\s+(?<y>-?\\d+)\\s+(?<text>.+)\\s*$", Pattern.CASE_INSENSITIVE);
*/

var textPattern = commandPattern("TEXT", signedArg, signedArg, `.+`)
