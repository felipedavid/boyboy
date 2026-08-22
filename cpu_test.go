package main

import "testing"

func newTestCPU() *CPU {
	rom := make([]byte, 0x8000)
	rom[0x147] = 0x00 // ROM ONLY
	cart, err := NewCartridge(rom, nil)
	if err != nil {
		panic(err)
	}
	bus := &Bus{Cart: cart}
	cpu := NewCPU(bus)
	cpu.PC = 0x0100
	return cpu
}

// load writes program bytes starting at PC (0x0100, within ROM bank 0).
func (c *CPU) load(program ...byte) {
	for i, b := range program {
		c.Bus.Cart.ROM[int(c.PC)+i] = b
	}
}

func TestOpcodeTableComplete(t *testing.T) {
	for i := 0; i < 256; i++ {
		if opcodes[i].Exec == nil {
			t.Errorf("opcodes[0x%02X] has no Exec", i)
		}
		if cbOpcodes[i].Exec == nil {
			t.Errorf("cbOpcodes[0x%02X] has no Exec", i)
		}
	}
}

func TestLDImmediate(t *testing.T) {
	c := newTestCPU()
	c.load(0x06, 0x42) // LD B,0x42
	cycles := c.Step()
	if c.B != 0x42 {
		t.Errorf("B = 0x%02X, want 0x42", c.B)
	}
	if cycles != 8 {
		t.Errorf("cycles = %d, want 8", cycles)
	}
}

func TestLDRegToReg(t *testing.T) {
	c := newTestCPU()
	c.C = 0x11
	c.load(0x41) // LD B,C
	c.Step()
	if c.B != 0x11 {
		t.Errorf("B = 0x%02X, want 0x11", c.B)
	}
}

func TestADDFlags(t *testing.T) {
	c := newTestCPU()
	c.A = 0x0F
	c.B = 0x01
	c.load(0x80) // ADD A,B
	c.Step()
	if c.A != 0x10 {
		t.Errorf("A = 0x%02X, want 0x10", c.A)
	}
	if !c.flag(FlagH) {
		t.Error("expected half-carry set")
	}
	if c.flag(FlagC) || c.flag(FlagZ) || c.flag(FlagN) {
		t.Error("expected only H set")
	}
}

func TestADDCarryAndZero(t *testing.T) {
	c := newTestCPU()
	c.A = 0xFF
	c.B = 0x01
	c.load(0x80) // ADD A,B
	c.Step()
	if c.A != 0x00 {
		t.Errorf("A = 0x%02X, want 0x00", c.A)
	}
	if !c.flag(FlagZ) || !c.flag(FlagC) || !c.flag(FlagH) {
		t.Errorf("F = 0x%02X, want Z,H,C all set", c.F)
	}
}

func TestSUBBorrow(t *testing.T) {
	c := newTestCPU()
	c.A = 0x00
	c.B = 0x01
	c.load(0x90) // SUB B
	c.Step()
	if c.A != 0xFF {
		t.Errorf("A = 0x%02X, want 0xFF", c.A)
	}
	if !c.flag(FlagC) || !c.flag(FlagH) || !c.flag(FlagN) {
		t.Errorf("F = 0x%02X, want N,H,C set", c.F)
	}
}

func TestINCDECHalfCarry(t *testing.T) {
	c := newTestCPU()
	c.A = 0x0F
	c.load(0x3C) // INC A
	c.Step()
	if c.A != 0x10 || !c.flag(FlagH) {
		t.Errorf("A=0x%02X F=0x%02X, want A=0x10 H set", c.A, c.F)
	}

	c2 := newTestCPU()
	c2.A = 0x00
	c2.load(0x3D) // DEC A
	c2.Step()
	if c2.A != 0xFF || !c2.flag(FlagH) || !c2.flag(FlagN) {
		t.Errorf("A=0x%02X F=0x%02X, want A=0xFF N,H set", c2.A, c2.F)
	}
}

func TestIndirectHL(t *testing.T) {
	c := newTestCPU()
	c.SetHL(0xC000) // WRAM
	c.Bus.Write(0xC000, 0x99)
	c.load(0x7E) // LD A,(HL)
	c.Step()
	if c.A != 0x99 {
		t.Errorf("A = 0x%02X, want 0x99", c.A)
	}
}

func TestJRTakenNotTaken(t *testing.T) {
	c := newTestCPU()
	c.setFlag(FlagZ, false)
	c.load(0x20, 0x05) // JR NZ,+5
	start := c.PC
	cycles := c.Step()
	if c.PC != start+2+5 {
		t.Errorf("PC = 0x%04X, want 0x%04X", c.PC, start+2+5)
	}
	if cycles != 12 {
		t.Errorf("cycles = %d, want 12", cycles)
	}

	c2 := newTestCPU()
	c2.setFlag(FlagZ, true)
	c2.load(0x20, 0x05) // JR NZ,+5 (not taken)
	start2 := c2.PC
	cycles2 := c2.Step()
	if c2.PC != start2+2 {
		t.Errorf("PC = 0x%04X, want 0x%04X", c2.PC, start2+2)
	}
	if cycles2 != 8 {
		t.Errorf("cycles = %d, want 8", cycles2)
	}
}

func TestCallRet(t *testing.T) {
	c := newTestCPU()
	c.SP = 0xFFFE
	c.load(0xCD, 0x00, 0xC0) // CALL 0xC000
	retAddr := c.PC + 3
	c.Step()
	if c.PC != 0xC000 {
		t.Errorf("PC = 0x%04X, want 0xC000", c.PC)
	}
	// place a RET at 0xC000 (WRAM, writable directly via bus)
	c.Bus.Write(0xC000, 0xC9)
	c.Step()
	if c.PC != retAddr {
		t.Errorf("PC after RET = 0x%04X, want 0x%04X", c.PC, retAddr)
	}
}

func TestPushPop(t *testing.T) {
	c := newTestCPU()
	c.SP = 0xFFFE
	c.SetBC(0x1234)
	c.load(0xC5, 0xD1) // PUSH BC; POP DE
	c.Step()
	c.Step()
	if c.DE() != 0x1234 {
		t.Errorf("DE = 0x%04X, want 0x1234", c.DE())
	}
}

func TestCBBitSetRes(t *testing.T) {
	c := newTestCPU()
	c.A = 0x00
	c.load(0xCB, 0xC7) // SET 0,A
	c.Step()
	if c.A != 0x01 {
		t.Errorf("A = 0x%02X, want 0x01", c.A)
	}

	c.PC = 0x0100
	c.load(0xCB, 0x47) // BIT 0,A (A=1, so Z should be clear)
	c.Step()
	if c.flag(FlagZ) {
		t.Error("expected Z clear, bit 0 is set")
	}

	c.PC = 0x0100
	c.load(0xCB, 0x87) // RES 0,A
	c.Step()
	if c.A != 0x00 {
		t.Errorf("A = 0x%02X, want 0x00", c.A)
	}
}

func TestInterruptDispatch(t *testing.T) {
	c := newTestCPU()
	c.SP = 0xFFFE
	c.PC = 0x0150
	c.IME = true
	c.Bus.IE = 0x01       // VBlank enabled
	c.Bus.IO[ioIF] = 0x01 // VBlank requested
	cycles := c.Step()
	if c.PC != 0x0040 {
		t.Errorf("PC = 0x%04X, want 0x0040 (VBlank vector)", c.PC)
	}
	if c.IME {
		t.Error("IME should be cleared on interrupt dispatch")
	}
	if c.Bus.IO[ioIF] != 0 {
		t.Errorf("IF = 0x%02X, want 0 (bit cleared)", c.Bus.IO[ioIF])
	}
	if cycles != 20 {
		t.Errorf("cycles = %d, want 20", cycles)
	}
	if c.pop16() != 0x0150 {
		t.Error("expected old PC pushed to stack")
	}
}

func TestEIDelayedEffect(t *testing.T) {
	c := newTestCPU()
	c.load(0xFB, 0x00, 0x00) // EI; NOP; NOP
	c.Step()                 // EI itself
	if c.IME {
		t.Error("IME should not be enabled immediately after EI")
	}
	c.Step() // instruction right after EI
	if !c.IME {
		t.Error("IME should be enabled after the instruction following EI")
	}
}

func TestHaltWakesOnPendingInterrupt(t *testing.T) {
	c := newTestCPU()
	c.load(0x76) // HALT
	c.Step()
	if !c.Halted {
		t.Fatal("expected Halted after HALT opcode")
	}

	c.Bus.IE = 0x01
	c.Bus.IO[ioIF] = 0x01
	c.Step()
	if c.Halted {
		t.Error("expected CPU to wake once an interrupt is pending")
	}
}
