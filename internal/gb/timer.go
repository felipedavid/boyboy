package gb

// I/O register offsets (within Bus.IO, i.e. addr-0xFF00) for the timer.
const (
	ioDIV  = 0x04
	ioTIMA = 0x05
	ioTMA  = 0x06
	ioTAC  = 0x07
)

// tacBit maps TAC's frequency-select bits (0-1) to the bit of the internal
// 16-bit DIV counter whose falling edge increments TIMA.
var tacBit = [4]uint16{9, 3, 5, 7}

// Tick advances the timer by the given number of T-cycles (the same unit
// CPU.Step returns). Called once per Step so the whole machine's timing
// stays in lockstep with the CPU's instruction-atomic stepping.
//
// DIV is the high byte of a free-running 16-bit counter; TIMA increments on
// a falling edge of the TAC-selected bit of that counter, and on overflow
// reloads from TMA and requests the timer interrupt after a 4-cycle delay
// (the real hardware's reload delay -- writes to TIMA during that window
// have quirky behavior that isn't modeled here, same class of gap as the
// documented HALT-bug omission).
func (b *Bus) Tick(cycles int) {
	for i := 0; i < cycles; i++ {
		old := b.divCounter
		b.divCounter++
		b.IO[ioDIV] = byte(b.divCounter >> 8)

		if b.timaOverflow {
			b.timaOverflowCycles--
			if b.timaOverflowCycles <= 0 {
				b.IO[ioTIMA] = b.IO[ioTMA]
				b.IO[ioIF] |= 0x04 // timer interrupt
				b.timaOverflow = false
			}
		}

		if b.IO[ioTAC]&0x04 != 0 {
			mask := uint16(1) << tacBit[b.IO[ioTAC]&0x03]
			if old&mask != 0 && b.divCounter&mask == 0 {
				b.IO[ioTIMA]++
				if b.IO[ioTIMA] == 0 {
					b.timaOverflow = true
					b.timaOverflowCycles = 4
				}
			}
		}
	}

	b.tickPPU(cycles)
	b.tickAPU(cycles)
}

// resetDIV implements the write-to-0xFF04 side effect: any write resets the
// whole internal counter (and thus the visible DIV register) to zero.
func (b *Bus) resetDIV() {
	b.divCounter = 0
	b.IO[ioDIV] = 0
}
