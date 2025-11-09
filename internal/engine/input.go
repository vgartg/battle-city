package engine

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Buttons is the state of one controller as a bit set.
type Buttons uint16

const (
	BtnUp Buttons = 1 << iota
	BtnRight
	BtnDown
	BtnLeft
	BtnFire
	BtnStart
	BtnBack
)

// BtnDirs is the whole cross.
const BtnDirs = BtnUp | BtnRight | BtnDown | BtnLeft

// Has reports whether every bit of b is set.
func (s Buttons) Has(b Buttons) bool { return s&b == b }

type keymap map[Buttons][]ebiten.Key

var (
	arrows = keymap{
		BtnUp: {ebiten.KeyArrowUp}, BtnRight: {ebiten.KeyArrowRight},
		BtnDown: {ebiten.KeyArrowDown}, BtnLeft: {ebiten.KeyArrowLeft},
		BtnFire: {ebiten.KeySpace, ebiten.KeyJ},
	}
	letters = keymap{
		BtnUp: {ebiten.KeyW}, BtnRight: {ebiten.KeyD}, BtnDown: {ebiten.KeyS}, BtnLeft: {ebiten.KeyA},
		BtnFire: {ebiten.KeyF},
	}
	system = keymap{
		BtnStart: {ebiten.KeyEnter, ebiten.KeyNumpadEnter},
		BtnBack:  {ebiten.KeyEscape},
	}
)

// Input polls keyboard and gamepads for both players.
type Input struct {
	Two        bool // two players share the keyboard
	Held, prev [2]Buttons
	pads       []ebiten.GamepadID
}

func NewInput() *Input { return &Input{} }

func (k keymap) held() (b Buttons) {
	for btn, keys := range k {
		for _, key := range keys {
			if ebiten.IsKeyPressed(key) {
				b |= btn
			}
		}
	}
	return b
}

// Poll reads the devices. Call it once per step.
func (in *Input) Poll() {
	in.prev = in.Held
	in.Held = [2]Buttons{arrows.held(), letters.held()}
	if !in.Two {
		in.Held = [2]Buttons{in.Held[0] | in.Held[1]}
	}
	in.Held[0] |= system.held()
	in.pads = ebiten.AppendGamepadIDs(in.pads[:0])
	for i, id := range in.pads {
		if !in.Two {
			i = 0
		}
		in.Held[i%2] |= pollPad(id)
	}
}

func pollPad(id ebiten.GamepadID) (b Buttons) {
	const dead = 0.4
	if !ebiten.IsStandardGamepadLayoutAvailable(id) {
		b = axis(ebiten.GamepadAxisValue(id, 0), ebiten.GamepadAxisValue(id, 1), dead)
		for i := range 4 {
			if ebiten.IsGamepadButtonPressed(id, ebiten.GamepadButton(i)) {
				b |= BtnFire
			}
		}
		if ebiten.IsGamepadButtonPressed(id, ebiten.GamepadButton7) {
			b |= BtnStart
		}
		return b
	}
	for sb, btn := range map[ebiten.StandardGamepadButton]Buttons{
		ebiten.StandardGamepadButtonLeftLeft:    BtnLeft,
		ebiten.StandardGamepadButtonLeftRight:   BtnRight,
		ebiten.StandardGamepadButtonLeftTop:     BtnUp,
		ebiten.StandardGamepadButtonLeftBottom:  BtnDown,
		ebiten.StandardGamepadButtonRightBottom: BtnFire,
		ebiten.StandardGamepadButtonRightRight:  BtnFire,
		ebiten.StandardGamepadButtonRightLeft:   BtnFire,
		ebiten.StandardGamepadButtonCenterRight: BtnStart,
		ebiten.StandardGamepadButtonCenterLeft:  BtnBack,
	} {
		if ebiten.IsStandardGamepadButtonPressed(id, sb) {
			b |= btn
		}
	}
	x := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal)
	y := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical)
	return b | axis(x, y, dead)
}

// axis turns a stick into one direction: tanks don't drive diagonally.
func axis(x, y, dead float64) Buttons {
	switch {
	case math.Max(math.Abs(x), math.Abs(y)) < dead:
		return 0
	case math.Abs(x) > math.Abs(y) && x > 0:
		return BtnRight
	case math.Abs(x) > math.Abs(y):
		return BtnLeft
	case y > 0:
		return BtnDown
	}
	return BtnUp
}

// Pressed reports buttons that any player pushed this step.
func (in *Input) Pressed(b Buttons) bool {
	return (in.Held[0]&^in.prev[0]|in.Held[1]&^in.prev[1])&b != 0
}
