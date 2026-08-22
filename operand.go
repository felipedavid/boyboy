package main

// operand8 and operand16 abstract "where does this instruction's data come
// from/go to" (a register, (HL), an immediate, ...) so the same executor
// body can be reused across many opcodes instead of writing one function
// per opcode.

type operand8 struct {
	get func(c *CPU) byte
	set func(c *CPU, v byte)
}

type operand16 struct {
	get func(c *CPU) uint16
	set func(c *CPU, v uint16)
}

var (
	opA = operand8{func(c *CPU) byte { return c.A }, func(c *CPU, v byte) { c.A = v }}
	opB = operand8{func(c *CPU) byte { return c.B }, func(c *CPU, v byte) { c.B = v }}
	opC = operand8{func(c *CPU) byte { return c.C }, func(c *CPU, v byte) { c.C = v }}
	opD = operand8{func(c *CPU) byte { return c.D }, func(c *CPU, v byte) { c.D = v }}
	opE = operand8{func(c *CPU) byte { return c.E }, func(c *CPU, v byte) { c.E = v }}
	opH = operand8{func(c *CPU) byte { return c.H }, func(c *CPU, v byte) { c.H = v }}
	opL = operand8{func(c *CPU) byte { return c.L }, func(c *CPU, v byte) { c.L = v }}

	// (HL) — the memory byte pointed to by HL.
	opHLind = operand8{
		func(c *CPU) byte { return c.Bus.Read(c.HL()) },
		func(c *CPU, v byte) { c.Bus.Write(c.HL(), v) },
	}

	// 8-bit immediate, fetched (and PC-advanced) when read.
	opImm8 = operand8{get: func(c *CPU) byte { return c.fetch8() }}
)

// regs8 is the standard SM83 3-bit register encoding order used throughout
// the unprefixed and CB-prefixed opcode tables.
var regs8 = [8]operand8{opB, opC, opD, opE, opH, opL, opHLind, opA}

var regs8Names = [8]string{"B", "C", "D", "E", "H", "L", "(HL)", "A"}

var (
	opBC = operand16{func(c *CPU) uint16 { return c.BC() }, func(c *CPU, v uint16) { c.SetBC(v) }}
	opDE = operand16{func(c *CPU) uint16 { return c.DE() }, func(c *CPU, v uint16) { c.SetDE(v) }}
	opHL = operand16{func(c *CPU) uint16 { return c.HL() }, func(c *CPU, v uint16) { c.SetHL(v) }}
	opSP = operand16{func(c *CPU) uint16 { return c.SP }, func(c *CPU, v uint16) { c.SP = v }}
	opAF = operand16{func(c *CPU) uint16 { return c.AF() }, func(c *CPU, v uint16) { c.SetAF(v) }}

	// 16-bit immediate, fetched (and PC-advanced) when read.
	opImm16 = operand16{get: func(c *CPU) uint16 { return c.fetch16() }}
)

// rp is the BC/DE/HL/SP grouping (INC rr, DEC rr, ADD HL,rr, LD rr,d16).
var rp = [4]operand16{opBC, opDE, opHL, opSP}
var rpNames = [4]string{"BC", "DE", "HL", "SP"}

// rp2 is the BC/DE/HL/AF grouping (PUSH rr, POP rr).
var rp2 = [4]operand16{opBC, opDE, opHL, opAF}
var rp2Names = [4]string{"BC", "DE", "HL", "AF"}

type condFn func(c *CPU) bool

// cond is the NZ/Z/NC/C condition-code grouping used by JR/JP/CALL/RET.
var cond = [4]condFn{
	func(c *CPU) bool { return !c.flag(FlagZ) },
	func(c *CPU) bool { return c.flag(FlagZ) },
	func(c *CPU) bool { return !c.flag(FlagC) },
	func(c *CPU) bool { return c.flag(FlagC) },
}
var condNames = [4]string{"NZ", "Z", "NC", "C"}
