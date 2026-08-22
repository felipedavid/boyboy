package main

func (c *CPU) fetch8() byte {
	v := c.Bus.Read(c.PC)
	c.PC++
	return v
}

func (c *CPU) fetch16() uint16 {
	lo := c.fetch8()
	hi := c.fetch8()
	return uint16(hi)<<8 | uint16(lo)
}

func (c *CPU) push16(v uint16) {
	c.SP--
	c.Bus.Write(c.SP, byte(v>>8))
	c.SP--
	c.Bus.Write(c.SP, byte(v))
}

func (c *CPU) pop16() uint16 {
	lo := c.Bus.Read(c.SP)
	c.SP++
	hi := c.Bus.Read(c.SP)
	c.SP++
	return uint16(hi)<<8 | uint16(lo)
}

// interruptVectors maps interrupt bit index (0..4, IE/IF bit order) to its
// service routine address: VBlank, LCD STAT, Timer, Serial, Joypad.
var interruptVectors = [5]uint16{0x40, 0x48, 0x50, 0x58, 0x60}

const ioIF = 0x0F // IF register offset within Bus.IO (0xFF0F - 0xFF00)

// Step executes exactly one instruction (or services one pending interrupt,
// or idles one step while halted) and returns the number of cycles it took.
// This atomic-instruction granularity is also what a debugger's "step"
// command needs — no separate stepping machinery required.
func (c *CPU) Step() int {
	imeToEnable := false
	if c.pendingIME {
		imeToEnable = true
		c.pendingIME = false
	}

	pending := c.Bus.IE & c.Bus.IO[ioIF] & 0x1F

	var cycles int
	switch {
	case c.Halted && pending == 0:
		cycles = 4
	default:
		if c.Halted {
			c.Halted = false
		}
		if c.IME && pending != 0 {
			cycles = c.serviceInterrupt(pending)
		} else {
			opcode := c.fetch8()
			var entry *Opcode
			if opcode == 0xCB {
				entry = &cbOpcodes[c.fetch8()]
			} else {
				entry = &opcodes[opcode]
			}
			cycles = entry.Exec(c)
		}
	}

	if imeToEnable {
		c.IME = true
	}

	// Every other timed component (timer now, PPU/APU later) advances in
	// lockstep with the CPU here, so Step stays the single atomic unit a
	// debugger steps the whole machine by -- not just the CPU.
	c.Bus.Tick(cycles)
	return cycles
}

func (c *CPU) serviceInterrupt(pending byte) int {
	c.IME = false
	c.Halted = false

	bit := 0
	for ; bit < 5; bit++ {
		if pending&(1<<bit) != 0 {
			break
		}
	}
	c.Bus.IO[ioIF] &^= 1 << bit

	c.push16(c.PC)
	c.PC = interruptVectors[bit]

	return 20
}
