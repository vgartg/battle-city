//go:build !js

package engine

func pollTouch() (one, two Buttons) { return 0, 0 }

// webKeys has no meaning off the web: ebiten reads the keyboard there.
func webKeys() (uint32, bool) { return 0, false }

// Touch reports whether the player uses on-screen buttons.
func Touch() bool { return false }

// ShowPad puts the on-screen buttons on the page or takes them away. Stick is
// how sensitive the cross is, from 1 to 5.
func ShowPad(on, two bool, stick int) {}
