package gb

// Button identifies one of the eight Game Boy buttons.
type Button int

const (
	ButtonRight Button = iota
	ButtonLeft
	ButtonUp
	ButtonDown
	ButtonA
	ButtonB
	ButtonSelect
	ButtonStart
)

// ioP1 is the P1/JOYP register offset within Bus.IO (0xFF00-0xFF00).
const ioP1 = 0x00

// joypadState tracks which buttons are currently held, independent of P1's
// select bits (bits 4-5) -- SetButton just updates this; the P1 register
// value is derived from it (and the current select bits) at read time.
type joypadState struct {
	pressed [8]bool
}

// readP1 computes P1/JOYP's value: bits 4-5 are the select lines as last
// written (1 = not selected), bits 0-3 report the held buttons of whichever
// group(s) are selected (0 = pressed), bits 6-7 always read 1.
func (b *Bus) readP1() byte {
	sel := b.IO[ioP1] & 0x30
	line := byte(0x0F)

	if sel&0x10 == 0 { // direction keys selected
		if b.joypad.pressed[ButtonRight] {
			line &^= 0x01
		}
		if b.joypad.pressed[ButtonLeft] {
			line &^= 0x02
		}
		if b.joypad.pressed[ButtonUp] {
			line &^= 0x04
		}
		if b.joypad.pressed[ButtonDown] {
			line &^= 0x08
		}
	}
	if sel&0x20 == 0 { // action keys selected
		if b.joypad.pressed[ButtonA] {
			line &^= 0x01
		}
		if b.joypad.pressed[ButtonB] {
			line &^= 0x02
		}
		if b.joypad.pressed[ButtonSelect] {
			line &^= 0x04
		}
		if b.joypad.pressed[ButtonStart] {
			line &^= 0x08
		}
	}

	return 0xC0 | sel | line
}

// SetButton updates one button's held state and, on a press (not release)
// of a button in a currently-selected group, requests the joypad interrupt
// (IF bit 4) -- matching real hardware, which fires it on a high-to-low
// transition of a selected P1 line.
func (b *Bus) SetButton(btn Button, pressed bool) {
	was := b.joypad.pressed[btn]
	b.joypad.pressed[btn] = pressed
	if !pressed || was {
		return
	}

	sel := b.IO[ioP1] & 0x30
	isDirection := btn <= ButtonDown
	if (isDirection && sel&0x10 == 0) || (!isDirection && sel&0x20 == 0) {
		b.IO[ioIF] |= 0x10
	}
}
