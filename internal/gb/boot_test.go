package gb

import "testing"

// TestSkipBootROM checks the documented DMG post-boot register/IO state
// (PLAN.md Milestone 5) lands exactly, since Blargg's test ROMs only
// exercise A/PC/SP indirectly (see runBlarggROM) and wouldn't catch a
// wrong value in, say, an unused NR register.
func TestSkipBootROM(t *testing.T) {
	cart := &Cartridge{ROM: make([]byte, 0x8000)}
	g := NewGameBoy(cart)
	g.SkipBootROM()

	if got := g.CPU.AF(); got != 0x01B0 {
		t.Errorf("AF = %#04x, want 0x01B0", got)
	}
	if got := g.CPU.BC(); got != 0x0013 {
		t.Errorf("BC = %#04x, want 0x0013", got)
	}
	if got := g.CPU.DE(); got != 0x00D8 {
		t.Errorf("DE = %#04x, want 0x00D8", got)
	}
	if got := g.CPU.HL(); got != 0x014D {
		t.Errorf("HL = %#04x, want 0x014D", got)
	}
	if g.CPU.SP != 0xFFFE {
		t.Errorf("SP = %#04x, want 0xFFFE", g.CPU.SP)
	}
	if g.CPU.PC != 0x0100 {
		t.Errorf("PC = %#04x, want 0x0100", g.CPU.PC)
	}
	if g.CPU.IME {
		t.Error("IME = true, want false")
	}

	ioWant := map[byte]byte{
		ioTAC:  0xF8,
		ioIF:   0xE1,
		ioLCDC: 0x91,
		ioSTAT: 0x85,
		ioBGP:  0xFC,
		ioDIV:  postBootDIV,
	}
	for reg, want := range ioWant {
		if got := g.Bus.IO[reg]; got != want {
			t.Errorf("IO[%#02x] = %#02x, want %#02x", reg, got, want)
		}
	}
}
