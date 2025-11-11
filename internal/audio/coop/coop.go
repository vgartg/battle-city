//go:build !js

// Package coop lets long calculations share the only thread a browser has.
package coop

// Yield does nothing here, threads are real.
func Yield() {}
