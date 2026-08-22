package main

// Opcode is one entry in the dispatch table: enough metadata to disassemble
// an instruction (Mnemonic, Length) plus the closure that executes it and
// returns the actual number of cycles consumed (which varies for
// conditional branches depending on whether they're taken).
type Opcode struct {
	Mnemonic string
	Length   byte
	Exec     func(c *CPU) int
}

func b2i8(b bool) int8 {
	if b {
		return 1
	}
	return 0
}

// --- 8-bit load -------------------------------------------------------

func ld8(dst, src operand8, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		dst.set(c, src.get(c))
		return cycles
	}
}

// --- 16-bit load / arithmetic ------------------------------------------

func ld16(dst, src operand16, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		dst.set(c, src.get(c))
		return cycles
	}
}

func inc16(op operand16) func(c *CPU) int {
	return func(c *CPU) int {
		op.set(c, op.get(c)+1)
		c.tick() // 16-bit register write has no bus access of its own
		return 8
	}
}

func dec16(op operand16) func(c *CPU) int {
	return func(c *CPU) int {
		op.set(c, op.get(c)-1)
		c.tick()
		return 8
	}
}

// ADD HL,rr
func addHL16(src operand16) func(c *CPU) int {
	return func(c *CPU) int {
		hl := c.HL()
		v := src.get(c)
		result := uint32(hl) + uint32(v)
		h := b2i8((hl&0xFFF)+(v&0xFFF) > 0xFFF)
		cy := b2i8(result > 0xFFFF)
		c.SetHL(uint16(result))
		c.setFlags(-1, 0, h, cy)
		c.tick()
		return 8
	}
}

// --- 8-bit ALU (A op= src) ---------------------------------------------

func add8(src operand8, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		a, v := c.A, src.get(c)
		result := int(a) + int(v)
		h := b2i8((a&0xF)+(v&0xF) > 0xF)
		c.A = byte(result)
		c.setFlags(b2i8(c.A == 0), 0, h, b2i8(result > 0xFF))
		return cycles
	}
}

func adc8(src operand8, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		a, v, carry := c.A, src.get(c), b2i8(c.flag(FlagC))
		result := int(a) + int(v) + int(carry)
		h := b2i8(int(a&0xF)+int(v&0xF)+int(carry) > 0xF)
		c.A = byte(result)
		c.setFlags(b2i8(c.A == 0), 0, h, b2i8(result > 0xFF))
		return cycles
	}
}

func sub8(src operand8, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		a, v := c.A, src.get(c)
		result := int(a) - int(v)
		h := b2i8(int(a&0xF) < int(v&0xF))
		c.A = byte(result)
		c.setFlags(b2i8(c.A == 0), 1, h, b2i8(a < v))
		return cycles
	}
}

func sbc8(src operand8, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		a, v, carry := c.A, src.get(c), b2i8(c.flag(FlagC))
		result := int(a) - int(v) - int(carry)
		h := b2i8(int(a&0xF)-int(v&0xF)-int(carry) < 0)
		c.A = byte(result)
		c.setFlags(b2i8(c.A == 0), 1, h, b2i8(result < 0))
		return cycles
	}
}

func and8(src operand8, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		c.A &= src.get(c)
		c.setFlags(b2i8(c.A == 0), 0, 1, 0)
		return cycles
	}
}

func or8(src operand8, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		c.A |= src.get(c)
		c.setFlags(b2i8(c.A == 0), 0, 0, 0)
		return cycles
	}
}

func xor8(src operand8, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		c.A ^= src.get(c)
		c.setFlags(b2i8(c.A == 0), 0, 0, 0)
		return cycles
	}
}

func cp8(src operand8, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		a, v := c.A, src.get(c)
		result := a - v
		h := b2i8(int(a&0xF) < int(v&0xF))
		c.setFlags(b2i8(result == 0), 1, h, b2i8(a < v))
		return cycles
	}
}

func inc8(op operand8, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		v := op.get(c) + 1
		op.set(c, v)
		c.setFlags(b2i8(v == 0), 0, b2i8(v&0xF == 0), -1)
		return cycles
	}
}

func dec8(op operand8, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		v := op.get(c) - 1
		op.set(c, v)
		c.setFlags(b2i8(v == 0), 1, b2i8(v&0xF == 0xF), -1)
		return cycles
	}
}

// --- rotates / shifts (CB-prefixed, generic over any operand8) ---------

func rlc(op operand8, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		v := op.get(c)
		carry := v >> 7
		v = v<<1 | carry
		op.set(c, v)
		c.setFlags(b2i8(v == 0), 0, 0, int8(carry))
		return cycles
	}
}

func rrc(op operand8, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		v := op.get(c)
		carry := v & 1
		v = v>>1 | carry<<7
		op.set(c, v)
		c.setFlags(b2i8(v == 0), 0, 0, int8(carry))
		return cycles
	}
}

func rl(op operand8, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		v := op.get(c)
		oldCarry := b2i8(c.flag(FlagC))
		newCarry := v >> 7
		v = v<<1 | byte(oldCarry)
		op.set(c, v)
		c.setFlags(b2i8(v == 0), 0, 0, int8(newCarry))
		return cycles
	}
}

func rr(op operand8, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		v := op.get(c)
		oldCarry := b2i8(c.flag(FlagC))
		newCarry := v & 1
		v = v>>1 | byte(oldCarry)<<7
		op.set(c, v)
		c.setFlags(b2i8(v == 0), 0, 0, int8(newCarry))
		return cycles
	}
}

func sla(op operand8, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		v := op.get(c)
		carry := v >> 7
		v <<= 1
		op.set(c, v)
		c.setFlags(b2i8(v == 0), 0, 0, int8(carry))
		return cycles
	}
}

func sra(op operand8, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		v := op.get(c)
		carry := v & 1
		v = v&0x80 | v>>1
		op.set(c, v)
		c.setFlags(b2i8(v == 0), 0, 0, int8(carry))
		return cycles
	}
}

func swap(op operand8, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		v := op.get(c)
		v = v<<4 | v>>4
		op.set(c, v)
		c.setFlags(b2i8(v == 0), 0, 0, 0)
		return cycles
	}
}

func srl(op operand8, cycles int) func(c *CPU) int {
	return func(c *CPU) int {
		v := op.get(c)
		carry := v & 1
		v >>= 1
		op.set(c, v)
		c.setFlags(b2i8(v == 0), 0, 0, int8(carry))
		return cycles
	}
}

// --- bit ops (CB-prefixed) ----------------------------------------------

func bit(n byte, op operand8, cycles int) func(c *CPU) int {
	mask := byte(1) << n
	return func(c *CPU) int {
		z := op.get(c)&mask == 0
		c.setFlags(b2i8(z), 0, 1, -1)
		return cycles
	}
}

func res(n byte, op operand8, cycles int) func(c *CPU) int {
	mask := ^(byte(1) << n)
	return func(c *CPU) int {
		op.set(c, op.get(c)&mask)
		return cycles
	}
}

func set(n byte, op operand8, cycles int) func(c *CPU) int {
	mask := byte(1) << n
	return func(c *CPU) int {
		op.set(c, op.get(c)|mask)
		return cycles
	}
}

// --- stack ---------------------------------------------------------------

func push(op operand16) func(c *CPU) int {
	return func(c *CPU) int {
		v := op.get(c)
		c.tick() // internal delay before the two pushes
		c.push16(v)
		return 16
	}
}

func pop(op operand16) func(c *CPU) int {
	return func(c *CPU) int {
		op.set(c, c.pop16())
		return 12
	}
}

// --- control flow ----------------------------------------------------------

func jr(c8 condFn, takenCycles, notTakenCycles int) func(c *CPU) int {
	return func(c *CPU) int {
		e := int8(c.fetch8())
		if c8 == nil || c8(c) {
			c.PC = uint16(int32(c.PC) + int32(e))
			c.tick() // internal: adding the offset to PC
			return takenCycles
		}
		return notTakenCycles
	}
}

func jp(c8 condFn, takenCycles, notTakenCycles int) func(c *CPU) int {
	return func(c *CPU) int {
		nn := c.fetch16()
		if c8 == nil || c8(c) {
			c.PC = nn
			c.tick() // internal: loading PC
			return takenCycles
		}
		return notTakenCycles
	}
}

func call(c8 condFn, takenCycles, notTakenCycles int) func(c *CPU) int {
	return func(c *CPU) int {
		nn := c.fetch16()
		if c8 == nil || c8(c) {
			c.tick() // internal delay before the two pushes
			c.push16(c.PC)
			c.PC = nn
			return takenCycles
		}
		return notTakenCycles
	}
}

func ret(c8 condFn, takenCycles, notTakenCycles int) func(c *CPU) int {
	return func(c *CPU) int {
		if c8 != nil {
			c.tick() // conditional RET always spends a cycle checking cc
		}
		if c8 == nil || c8(c) {
			c.PC = c.pop16()
			c.tick() // internal: loading PC
			return takenCycles
		}
		return notTakenCycles
	}
}

func rst(vector uint16) func(c *CPU) int {
	return func(c *CPU) int {
		c.tick() // internal delay before the two pushes
		c.push16(c.PC)
		c.PC = vector
		return 16
	}
}
