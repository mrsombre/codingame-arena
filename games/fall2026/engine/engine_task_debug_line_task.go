// Package engine
// Source: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/debug/LineTask.java
package engine

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/debug/LineTask.java:13-13

public static final Pattern pattern = Pattern.compile("^\\s*(?<action>LINE)\\s+(?<x1>-?\\d+)\\s+(?<y1>-?\\d+)\\s+(?<x2>-?\\d+)\\s+(?<y2>-?\\d+)\\s*$", Pattern.CASE_INSENSITIVE);
*/

var linePattern = commandPattern("LINE", signedArg, signedArg, signedArg, signedArg)
