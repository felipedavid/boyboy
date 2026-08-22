package main

import "fmt"

var rotNames = [8]string{"RLC", "RRC", "RL", "RR", "SLA", "SRA", "SWAP", "SRL"}

// rotOp8 returns the generic executor for rot/shift[y] on an operand8.
func rotOp8(y byte, op operand8, cycles int) func(c *CPU) int {
	switch y {
	case 0:
		return rlc(op, cycles)
	case 1:
		return rrc(op, cycles)
	case 2:
		return rl(op, cycles)
	case 3:
		return rr(op, cycles)
	case 4:
		return sla(op, cycles)
	case 5:
		return sra(op, cycles)
	case 6:
		return swap(op, cycles)
	default: // 7
		return srl(op, cycles)
	}
}

func buildCBOpcode(op byte) Opcode {
	x := op >> 6
	y := (op >> 3) & 7
	z := op & 7
	indirect := z == 6

	switch x {
	case 0:
		cycles := 8
		if indirect {
			cycles = 16
		}
		return Opcode{rotNames[y] + " " + regs8Names[z], 2, rotOp8(y, regs8[z], cycles)}
	case 1:
		cycles := 8
		if indirect {
			cycles = 12
		}
		return Opcode{fmt.Sprintf("BIT %d,%s", y, regs8Names[z]), 2, bit(y, regs8[z], cycles)}
	case 2:
		cycles := 8
		if indirect {
			cycles = 16
		}
		return Opcode{fmt.Sprintf("RES %d,%s", y, regs8Names[z]), 2, res(y, regs8[z], cycles)}
	default: // 3
		cycles := 8
		if indirect {
			cycles = 16
		}
		return Opcode{fmt.Sprintf("SET %d,%s", y, regs8Names[z]), 2, set(y, regs8[z], cycles)}
	}
}
