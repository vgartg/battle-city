package engine

import "syscall/js"

// The on-screen buttons live in web/index.html, which shares these functions.
var (
	readPad  = js.Global().Get("readPad")
	readKeys = js.Global().Get("readKeys")
	padUsed  = js.Global().Get("padUsed")
	setupPad = js.Global().Get("setupPad")
)

// webKeys reads the keyboard from the page's own listeners. The low byte is the
// arrow board, the next the letters, the next Enter and Escape; see index.html.
func webKeys() (uint32, bool) {
	if readKeys.Type() != js.TypeFunction {
		return 0, false
	}
	return uint32(readKeys.Invoke().Int()), true
}

func pollTouch() (one, two Buttons) {
	if readPad.Type() != js.TypeFunction {
		return 0, 0
	}
	v := readPad.Invoke().Int()
	return Buttons(v & 0xff), Buttons(v >> 8)
}

// Touch reports whether the player uses on-screen buttons.
func Touch() bool {
	return padUsed.Type() == js.TypeFunction && padUsed.Invoke().Bool()
}

// ShowPad puts the on-screen buttons on the page or takes them away. Stick is
// how sensitive the cross is, from 1 to 5.
func ShowPad(on, two bool, stick int) {
	if setupPad.Type() == js.TypeFunction {
		setupPad.Invoke(on, two, stick)
	}
}
