package main

// Flags in F, the low nibble of which is always zero.
const (
	FlagZ = 1 << 7 // Zero
	FlagN = 1 << 6 // Subtract
	FlagH = 1 << 5 // Half carry
	FlagC = 1 << 4 // Carry
)

// CPU is the SM83 core. Registers are plain exported fields — no
// getters/setters — so a debugger can read and write them directly.
type CPU struct {
	A, F byte
	B, C byte
	D, E byte
	H, L byte
	SP   uint16
	PC   uint16

	IME        bool // interrupt master enable
	pendingIME bool // EI takes effect after the *next* instruction, not immediately
	Halted     bool
	Stopped    bool

	Bus *Bus
}

func NewCPU(bus *Bus) *CPU {
	return &CPU{Bus: bus}
}

func (c *CPU) AF() uint16 { return uint16(c.A)<<8 | uint16(c.F) }
func (c *CPU) BC() uint16 { return uint16(c.B)<<8 | uint16(c.C) }
func (c *CPU) DE() uint16 { return uint16(c.D)<<8 | uint16(c.E) }
func (c *CPU) HL() uint16 { return uint16(c.H)<<8 | uint16(c.L) }

func (c *CPU) SetAF(v uint16) { c.A = byte(v >> 8); c.F = byte(v) & 0xF0 }
func (c *CPU) SetBC(v uint16) { c.B = byte(v >> 8); c.C = byte(v) }
func (c *CPU) SetDE(v uint16) { c.D = byte(v >> 8); c.E = byte(v) }
func (c *CPU) SetHL(v uint16) { c.H = byte(v >> 8); c.L = byte(v) }

func (c *CPU) flag(mask byte) bool { return c.F&mask != 0 }

func (c *CPU) setFlag(mask byte, set bool) {
	if set {
		c.F |= mask
	} else {
		c.F &^= mask
	}
}

// setFlags updates Z N H C in one call. Pass -1 for a flag to leave it
// unchanged (many instructions only touch a subset of the flags).
func (c *CPU) setFlags(z, n, h, cy int8) {
	if z >= 0 {
		c.setFlag(FlagZ, z != 0)
	}
	if n >= 0 {
		c.setFlag(FlagN, n != 0)
	}
	if h >= 0 {
		c.setFlag(FlagH, h != 0)
	}
	if cy >= 0 {
		c.setFlag(FlagC, cy != 0)
	}
}

func b2i8(b bool) int8 {
	if b {
		return 1
	}
	return 0
}
