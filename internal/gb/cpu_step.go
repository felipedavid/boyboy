package gb

// tick advances every other timed component (the timer now, PPU/APU later)
// by one M-cycle with no bus access -- an "internal" cycle real hardware
// spends deciding/computing rather than touching memory.
func (c *CPU) tick() { c.Bus.Tick(4) }

// rb and wb are the CPU's only bus accessors during instruction execution:
// each one is exactly one M-cycle, ticked at the moment it happens. This is
// what makes Bus state (DIV/TIMA, later PPU) advance in the hardware-accurate
// position *within* an instruction, not just by the right total afterward --
// required for Blargg's mem_timing, which uses the timer as a reference
// clock to check exactly when in an instruction a memory access lands.
func (c *CPU) rb(addr uint16) byte {
	v := c.Bus.Read(addr)
	c.tick()
	return v
}

func (c *CPU) wb(addr uint16, v byte) {
	c.Bus.Write(addr, v)
	c.tick()
}

func (c *CPU) fetch8() byte {
	v := c.rb(c.PC)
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
	c.wb(c.SP, byte(v>>8))
	c.SP--
	c.wb(c.SP, byte(v))
}

func (c *CPU) pop16() uint16 {
	lo := c.rb(c.SP)
	c.SP++
	hi := c.rb(c.SP)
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
		c.tick()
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

	// Ticking already happened inline (via rb/wb/tick) as each M-cycle of
	// the instruction/interrupt-dispatch/halt-idle actually occurred above,
	// so Bus state is already advanced by the time we get here -- no lump
	// tick needed (or wanted: it would double-tick and desync DIV/TIMA).
	return cycles
}

func (c *CPU) serviceInterrupt(pending byte) int {
	c.IME = false
	c.Halted = false

	c.tick() // 2 internal M-cycles before the push (branch/decision)
	c.tick()

	bit := 0
	for ; bit < 5; bit++ {
		if pending&(1<<bit) != 0 {
			break
		}
	}
	c.Bus.IO[ioIF] &^= 1 << bit

	c.push16(c.PC) // 2 M-cycles
	c.PC = interruptVectors[bit]
	c.tick() // 1 internal M-cycle loading PC with the vector

	return 20
}

// Disassemble reads the instruction at addr (via the side-effect-free
// Bus.Read, not the cycle-ticking rb) and returns its mnemonic and length
// in bytes, for a debugger to render without disturbing emulator state.
func Disassemble(bus *Bus, addr uint16) (mnemonic string, length uint16) {
	op := bus.Read(addr)
	if op == 0xCB {
		entry := &cbOpcodes[bus.Read(addr+1)]
		return entry.Mnemonic, 2
	}
	entry := &opcodes[op]
	return entry.Mnemonic, uint16(entry.Length)
}
