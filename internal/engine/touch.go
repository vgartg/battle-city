//go:build !js

package engine

// Touch reports whether the player uses on-screen buttons.
func Touch() bool { return false }
