// Package engine
// Source: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/InputError.java
package engine

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/InputError.java:4-11

public static final int UNKNOWN_COMMAND = 1;
public static final int NOT_AVAILABLE = 2;
public static final int INVALID_NODE = 3;
public static final int INVALID_TRIANGLE = 4;
public static final int CANT_BE_APPLIED = 5;
public static final int CANT_ADD_PATH = 6;
public static final int POSITIVE_AMOUNT = 7;
public static final int NOT_NEAR_TRIANGLE = 8;
*/

const (
	UNKNOWN_COMMAND   = 1
	NOT_AVAILABLE     = 2
	INVALID_NODE      = 3
	INVALID_TRIANGLE  = 4
	CANT_BE_APPLIED   = 5
	CANT_ADD_PATH     = 6
	POSITIVE_AMOUNT   = 7
	NOT_NEAR_TRIANGLE = 8
)

// InputError is a rejected command. A critical error ends the match.
type InputError struct {
	Message   string
	ErrorCode int
	Critical  bool
}

func NewInputError(message string, errorCode int, critical bool) *InputError {
	return &InputError{Message: message, ErrorCode: errorCode, Critical: critical}
}
