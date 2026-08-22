package gb

// postBootIO holds the documented DMG post-boot I/O register values (Pan
// Docs "Power Up Sequence"), keyed by offset within Bus.IO (addr-0xFF00).
// Registers not listed here stay zero, matching real hardware -- notably
// OBP0/OBP1, which the boot ROM never initializes and are left as garbage
// on real hardware but zero here.
var postBootIO = map[byte]byte{
	0x00: 0xCF, // P1/JOYP
	0x02: 0x7E, // SC
	0x07: 0xF8, // TAC
	0x0F: 0xE1, // IF
	0x10: 0x80, // NR10
	0x11: 0xBF, // NR11
	0x12: 0xF3, // NR12
	0x14: 0xBF, // NR14
	0x16: 0x3F, // NR21
	0x19: 0xBF, // NR24
	0x1A: 0x7F, // NR30
	0x1B: 0xFF, // NR31
	0x1C: 0x9F, // NR32
	0x1E: 0xBF, // NR34
	0x20: 0xFF, // NR41
	0x23: 0xBF, // NR44
	0x24: 0x77, // NR50
	0x25: 0xF3, // NR51
	0x26: 0xF1, // NR52
	0x40: 0x91, // LCDC
	0x41: 0x85, // STAT
	0x47: 0xFC, // BGP
}

// postBootDIV is the internal DIV counter's high byte immediately after the
// real boot ROM hands off to the game -- it depends on exactly how long the
// boot ROM took to run, but 0xAB is the commonly documented DMG value and
// is what this skip-boot init reproduces (only the high byte is
// observable, so the low byte is inconsequential).
const postBootDIV = 0xAB

// SkipBootROM initializes CPU and I/O register state directly to the
// documented DMG post-boot values and jumps to PC=0x0100, skipping
// emulation of the physical boot ROM (PLAN.md Milestone 5: no logo
// scroll/chime, but into the game in one step).
//
// I/O registers are written directly to Bus.IO rather than through
// Bus.Write, because Write special-cases STAT (guards bits 0-2) and LY
// (read-only) for game code -- the boot handoff needs to set the real
// underlying values those guards normally protect.
func (g *GameBoy) SkipBootROM() {
	g.CPU.SetAF(0x01B0)
	g.CPU.SetBC(0x0013)
	g.CPU.SetDE(0x00D8)
	g.CPU.SetHL(0x014D)
	g.CPU.SP = 0xFFFE
	g.CPU.PC = 0x0100
	g.CPU.IME = false
	g.CPU.Halted = false

	for reg, val := range postBootIO {
		g.Bus.IO[reg] = val
	}

	g.Bus.divCounter = uint16(postBootDIV) << 8
	g.Bus.IO[ioDIV] = postBootDIV
}
