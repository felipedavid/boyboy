package main

import "fmt"

// opcodes and cbOpcodes are built once at package init from the canonical
// SM83 opcode encoding (the same x/y/z bit-field decomposition documented
// for the Z80 family, minus the handful of Z80 ops the SM83 doesn't have).
// Building it programmatically from the bit fields, instead of writing out
// 500 literal table rows, is both less error-prone and matches PLAN.md's
// guidance to write one general executor per instruction class rather than
// one-off functions per opcode.
var opcodes [256]Opcode
var cbOpcodes [256]Opcode

func illegal(op byte) func(c *CPU) int {
	return func(c *CPU) int {
		panic(fmt.Sprintf("illegal opcode 0x%02X at PC=0x%04X", op, c.PC-1))
	}
}

var aluNames = [8]string{"ADD", "ADC", "SUB", "SBC", "AND", "XOR", "OR", "CP"}

// aluOp8 returns the generic executor for alu[y] A,src.
func aluOp8(y byte, src operand8, cycles int) func(c *CPU) int {
	switch y {
	case 0:
		return add8(src, cycles)
	case 1:
		return adc8(src, cycles)
	case 2:
		return sub8(src, cycles)
	case 3:
		return sbc8(src, cycles)
	case 4:
		return and8(src, cycles)
	case 5:
		return xor8(src, cycles)
	case 6:
		return or8(src, cycles)
	default: // 7
		return cp8(src, cycles)
	}
}

func init() {
	for op := 0; op < 256; op++ {
		opcodes[op] = buildOpcode(byte(op))
	}
	for op := 0; op < 256; op++ {
		cbOpcodes[op] = buildCBOpcode(byte(op))
	}
}

func buildOpcode(op byte) Opcode {
	x := op >> 6
	y := (op >> 3) & 7
	z := op & 7
	p := y >> 1
	q := y & 1

	switch x {
	case 0:
		switch z {
		case 0:
			switch {
			case y == 0:
				return Opcode{"NOP", 1, func(c *CPU) int { return 4 }}
			case y == 1:
				return Opcode{"LD (nn),SP", 3, func(c *CPU) int {
					addr := c.fetch16()
					c.wb(addr, byte(c.SP))
					c.wb(addr+1, byte(c.SP>>8))
					return 20
				}}
			case y == 2:
				return Opcode{"STOP", 2, func(c *CPU) int {
					c.fetch8() // STOP is always followed by 0x00
					c.Stopped = true
					return 4
				}}
			case y == 3:
				return Opcode{"JR d", 2, jr(nil, 12, 12)}
			default: // y = 4..7
				cc := cond[y-4]
				return Opcode{"JR " + condNames[y-4] + ",d", 2, jr(cc, 12, 8)}
			}
		case 1:
			if q == 0 {
				return Opcode{"LD " + rpNames[p] + ",nn", 3, ld16(rp[p], opImm16, 12)}
			}
			return Opcode{"ADD HL," + rpNames[p], 1, addHL16(rp[p])}
		case 2:
			var target operand8
			var name string
			switch p {
			case 0:
				target, name = operand8{get: func(c *CPU) byte { return c.rb(c.BC()) }, set: func(c *CPU, v byte) { c.wb(c.BC(), v) }}, "(BC)"
			case 1:
				target, name = operand8{get: func(c *CPU) byte { return c.rb(c.DE()) }, set: func(c *CPU, v byte) { c.wb(c.DE(), v) }}, "(DE)"
			case 2:
				target, name = operand8{
					get: func(c *CPU) byte { v := c.rb(c.HL()); c.SetHL(c.HL() + 1); return v },
					set: func(c *CPU, v byte) { c.wb(c.HL(), v); c.SetHL(c.HL() + 1) },
				}, "(HL+)"
			default: // 3
				target, name = operand8{
					get: func(c *CPU) byte { v := c.rb(c.HL()); c.SetHL(c.HL() - 1); return v },
					set: func(c *CPU, v byte) { c.wb(c.HL(), v); c.SetHL(c.HL() - 1) },
				}, "(HL-)"
			}
			if q == 0 {
				return Opcode{"LD " + name + ",A", 1, ld8(target, opA, 8)}
			}
			return Opcode{"LD A," + name, 1, ld8(opA, target, 8)}
		case 3:
			if q == 0 {
				return Opcode{"INC " + rpNames[p], 1, inc16(rp[p])}
			}
			return Opcode{"DEC " + rpNames[p], 1, dec16(rp[p])}
		case 4:
			cycles := 4
			if y == 6 {
				cycles = 12
			}
			return Opcode{"INC " + regs8Names[y], 1, inc8(regs8[y], cycles)}
		case 5:
			cycles := 4
			if y == 6 {
				cycles = 12
			}
			return Opcode{"DEC " + regs8Names[y], 1, dec8(regs8[y], cycles)}
		case 6:
			cycles := 8
			if y == 6 {
				cycles = 12
			}
			return Opcode{"LD " + regs8Names[y] + ",n", 2, ld8(regs8[y], opImm8, cycles)}
		default: // z == 7
			switch y {
			case 0:
				return Opcode{"RLCA", 1, func(c *CPU) int {
					carry := c.A >> 7
					c.A = c.A<<1 | carry
					c.setFlags(0, 0, 0, int8(carry))
					return 4
				}}
			case 1:
				return Opcode{"RRCA", 1, func(c *CPU) int {
					carry := c.A & 1
					c.A = c.A>>1 | carry<<7
					c.setFlags(0, 0, 0, int8(carry))
					return 4
				}}
			case 2:
				return Opcode{"RLA", 1, func(c *CPU) int {
					oldCarry := b2i8(c.flag(FlagC))
					newCarry := c.A >> 7
					c.A = c.A<<1 | byte(oldCarry)
					c.setFlags(0, 0, 0, int8(newCarry))
					return 4
				}}
			case 3:
				return Opcode{"RRA", 1, func(c *CPU) int {
					oldCarry := b2i8(c.flag(FlagC))
					newCarry := c.A & 1
					c.A = c.A>>1 | byte(oldCarry)<<7
					c.setFlags(0, 0, 0, int8(newCarry))
					return 4
				}}
			case 4:
				return Opcode{"DAA", 1, daa}
			case 5:
				return Opcode{"CPL", 1, func(c *CPU) int {
					c.A = ^c.A
					c.setFlags(-1, 1, 1, -1)
					return 4
				}}
			case 6:
				return Opcode{"SCF", 1, func(c *CPU) int {
					c.setFlags(-1, 0, 0, 1)
					return 4
				}}
			default: // 7
				return Opcode{"CCF", 1, func(c *CPU) int {
					c.setFlags(-1, 0, 0, b2i8(!c.flag(FlagC)))
					return 4
				}}
			}
		}
	case 1:
		if op == 0x76 {
			return Opcode{"HALT", 1, func(c *CPU) int {
				c.Halted = true
				return 4
			}}
		}
		cycles := 4
		if y == 6 || z == 6 {
			cycles = 8
		}
		return Opcode{"LD " + regs8Names[y] + "," + regs8Names[z], 1, ld8(regs8[y], regs8[z], cycles)}
	case 2:
		cycles := 4
		if z == 6 {
			cycles = 8
		}
		return Opcode{aluNames[y] + " A," + regs8Names[z], 1, aluOp8(y, regs8[z], cycles)}
	default: // x == 3
		switch z {
		case 0:
			switch {
			case y <= 3:
				return Opcode{"RET " + condNames[y], 1, ret(cond[y], 20, 8)}
			case y == 4:
				return Opcode{"LDH (n),A", 2, func(c *CPU) int {
					n := c.fetch8()
					c.wb(0xFF00+uint16(n), c.A)
					return 12
				}}
			case y == 5:
				return Opcode{"ADD SP,d", 2, addSPe8}
			case y == 6:
				return Opcode{"LDH A,(n)", 2, func(c *CPU) int {
					n := c.fetch8()
					c.A = c.rb(0xFF00 + uint16(n))
					return 12
				}}
			default: // 7
				return Opcode{"LD HL,SP+d", 2, ldHLSPe8}
			}
		case 1:
			if q == 0 {
				return Opcode{"POP " + rp2Names[p], 1, pop(rp2[p])}
			}
			switch p {
			case 0:
				return Opcode{"RET", 1, ret(nil, 16, 16)}
			case 1:
				return Opcode{"RETI", 1, func(c *CPU) int {
					c.PC = c.pop16()
					c.tick() // internal: loading PC
					c.IME = true
					return 16
				}}
			case 2:
				return Opcode{"JP HL", 1, func(c *CPU) int {
					c.PC = c.HL()
					return 4
				}}
			default: // 3
				return Opcode{"LD SP,HL", 1, func(c *CPU) int {
					c.SP = c.HL()
					c.tick() // internal: 16-bit register-to-register transfer
					return 8
				}}
			}
		case 2:
			switch {
			case y <= 3:
				return Opcode{"JP " + condNames[y] + ",nn", 3, jp(cond[y], 16, 12)}
			case y == 4:
				return Opcode{"LD (C),A", 1, func(c *CPU) int {
					c.wb(0xFF00+uint16(c.C), c.A)
					return 8
				}}
			case y == 5:
				return Opcode{"LD (nn),A", 3, func(c *CPU) int {
					c.wb(c.fetch16(), c.A)
					return 16
				}}
			case y == 6:
				return Opcode{"LD A,(C)", 1, func(c *CPU) int {
					c.A = c.rb(0xFF00 + uint16(c.C))
					return 8
				}}
			default: // 7
				return Opcode{"LD A,(nn)", 3, func(c *CPU) int {
					c.A = c.rb(c.fetch16())
					return 16
				}}
			}
		case 3:
			switch y {
			case 0:
				return Opcode{"JP nn", 3, jp(nil, 16, 16)}
			case 1:
				return Opcode{"PREFIX CB", 1, illegal(op)} // intercepted in Step, never dispatched here
			case 6:
				return Opcode{"DI", 1, func(c *CPU) int {
					c.IME = false
					c.pendingIME = false
					return 4
				}}
			case 7:
				return Opcode{"EI", 1, func(c *CPU) int {
					c.pendingIME = true
					return 4
				}}
			default: // 2,3,4,5
				return Opcode{"ILLEGAL", 1, illegal(op)}
			}
		case 4:
			if y <= 3 {
				return Opcode{"CALL " + condNames[y] + ",nn", 3, call(cond[y], 24, 12)}
			}
			return Opcode{"ILLEGAL", 1, illegal(op)}
		case 5:
			if q == 0 {
				return Opcode{"PUSH " + rp2Names[p], 1, push(rp2[p])}
			}
			if p == 0 {
				return Opcode{"CALL nn", 3, call(nil, 24, 24)}
			}
			return Opcode{"ILLEGAL", 1, illegal(op)}
		case 6:
			return Opcode{aluNames[y] + " A,n", 2, aluOp8(y, opImm8, 8)}
		default: // 7
			return Opcode{fmt.Sprintf("RST %02Xh", y*8), 1, rst(uint16(y) * 8)}
		}
	}
}

func daa(c *CPU) int {
	a := c.A
	adjust := byte(0)
	carry := false
	if c.flag(FlagH) || (!c.flag(FlagN) && a&0xF > 9) {
		adjust |= 0x06
	}
	if c.flag(FlagC) || (!c.flag(FlagN) && a > 0x99) {
		adjust |= 0x60
		carry = true
	}
	if c.flag(FlagN) {
		a -= adjust
	} else {
		a += adjust
	}
	c.A = a
	c.setFlags(b2i8(a == 0), -1, 0, b2i8(carry))
	return 4
}

func addSPe8(c *CPU) int {
	e := int8(c.fetch8())
	sp := c.SP
	h := b2i8((sp&0xF)+(uint16(byte(e))&0xF) > 0xF)
	cy := b2i8((sp&0xFF)+(uint16(byte(e))&0xFF) > 0xFF)
	c.SP = uint16(int32(sp) + int32(e))
	c.setFlags(0, 0, h, cy)
	c.tick() // internal: two extra M-cycles to actually apply the result to SP
	c.tick()
	return 16
}

func ldHLSPe8(c *CPU) int {
	e := int8(c.fetch8())
	sp := c.SP
	h := b2i8((sp&0xF)+(uint16(byte(e))&0xF) > 0xF)
	cy := b2i8((sp&0xFF)+(uint16(byte(e))&0xFF) > 0xFF)
	c.SetHL(uint16(int32(sp) + int32(e)))
	c.setFlags(0, 0, h, cy)
	c.tick() // internal: applying the result to HL
	return 12
}
