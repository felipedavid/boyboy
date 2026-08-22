package gb

// I/O register offsets (within Bus.IO, i.e. addr-0xFF00) for the PPU.
const (
	ioLCDC = 0x40
	ioSTAT = 0x41
	ioSCY  = 0x42
	ioSCX  = 0x43
	ioLY   = 0x44
	ioLYC  = 0x45
	ioBGP  = 0x47
	ioOBP0 = 0x48
	ioOBP1 = 0x49
	ioWY   = 0x4A
	ioWX   = 0x4B
)

// STAT mode values (bits 0-1).
const (
	modeHBlank   = 0
	modeVBlank   = 1
	modeOAM      = 2
	modeTransfer = 3
)

// Dot (T-cycle) counts for a scanline-based renderer: fixed-length mode 3
// rather than the real hardware's sprite/window-dependent 172-289 range,
// per PLAN.md's explicit allowance ("don't try to do full pixel-FIFO
// accuracy yet"). The three still sum to a real scanline's 456 dots.
const (
	dotsOAM      = 80
	dotsTransfer = 172
	dotsHBlank   = 204
	dotsPerLine  = dotsOAM + dotsTransfer + dotsHBlank // 456

	linesVisible = 144 // 0-143 are drawn; 144-153 are VBlank
	linesTotal   = 154
)

const (
	ScreenW = 160
	ScreenH = 144
)

// setSTATMode updates STAT's mode bits (0-1) without disturbing the
// interrupt-enable bits (3-6) or the LYC-coincidence flag (2).
func (b *Bus) setSTATMode(mode byte) {
	b.IO[ioSTAT] = (b.IO[ioSTAT] &^ 0x03) | mode
}

// updateLYC recomputes the STAT coincidence flag (bit 2) after LY changes,
// firing the STAT interrupt on the rising edge if LYC-interrupt (bit 6) is
// enabled. Real hardware also re-checks on a mid-line LYC write; that's not
// modeled here (same class of documented simplification as the timer's
// TIMA-reload-write quirk).
func (b *Bus) updateLYC() {
	match := b.IO[ioLY] == b.IO[ioLYC]
	wasSet := b.IO[ioSTAT]&0x04 != 0

	if match {
		b.IO[ioSTAT] |= 0x04
	} else {
		b.IO[ioSTAT] &^= 0x04
	}

	if match && !wasSet && b.IO[ioSTAT]&0x40 != 0 {
		b.IO[ioIF] |= 0x02 // STAT interrupt
	}
}

// tickPPU advances the PPU's dot counter and OAM/Transfer/HBlank/VBlank
// mode state machine by the given number of T-cycles, rendering a
// scanline into Framebuffer at the end of each line's Transfer mode and
// requesting VBlank/STAT interrupts at the documented transition points.
//
// Called from Bus.Tick (timer.go) alongside the timer, so the PPU advances
// in lockstep with the CPU's per-M-cycle ticking -- same reasoning as the
// timer: a debugger stepping the whole machine one instruction at a time
// still sees correct PPU state, not just correct totals.
func (b *Bus) tickPPU(cycles int) {
	if b.IO[ioLCDC]&0x80 == 0 { // LCD off: PPU idle, state frozen
		return
	}

	for i := 0; i < cycles; i++ {
		b.ppuDots++
		mode := b.IO[ioSTAT] & 0x03

		switch mode {
		case modeOAM:
			if b.ppuDots == dotsOAM {
				b.setSTATMode(modeTransfer)
			}

		case modeTransfer:
			if b.ppuDots == dotsOAM+dotsTransfer {
				b.renderScanline(b.IO[ioLY])
				b.setSTATMode(modeHBlank)
				if b.IO[ioSTAT]&0x08 != 0 {
					b.IO[ioIF] |= 0x02
				}
			}

		case modeHBlank, modeVBlank:
			if b.ppuDots == dotsPerLine {
				b.ppuDots = 0

				ly := b.IO[ioLY] + 1
				if ly == linesTotal {
					ly = 0
				}
				b.IO[ioLY] = ly
				b.updateLYC()

				switch {
				case ly == linesVisible:
					b.setSTATMode(modeVBlank)
					b.IO[ioIF] |= 0x01 // VBlank fires unconditionally
					if b.IO[ioSTAT]&0x10 != 0 {
						b.IO[ioIF] |= 0x02
					}
				case ly < linesVisible:
					b.setSTATMode(modeOAM)
					if b.IO[ioSTAT]&0x20 != 0 {
						b.IO[ioIF] |= 0x02
					}
				}
				// else: still inside VBlank (ly in 145-153), mode unchanged.
			}
		}
	}
}

// renderScanline fills Framebuffer's row `ly` with background/window/sprite
// pixels. TODO(milestone-4): stub until tile/sprite rendering lands --
// currently just clears the row so Framebuffer always holds a defined
// value.
func (b *Bus) renderScanline(ly byte) {
	if ly >= ScreenH {
		return
	}
	row := b.Framebuffer[int(ly)*ScreenW : int(ly)*ScreenW+ScreenW]
	for i := range row {
		row[i] = 0
	}
}
