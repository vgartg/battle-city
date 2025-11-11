// Package coop lets long calculations share the only thread a browser has.
package coop

import "time"

const (
	slice = 3 * time.Millisecond
	rest  = 4 * time.Millisecond
)

var last = time.Now()

// Yield gives the browser a chance to draw a frame. Call it often, it only
// stops when the current slice of time is used up.
func Yield() {
	if time.Since(last) < slice {
		return
	}
	time.Sleep(rest)
	last = time.Now()
}
