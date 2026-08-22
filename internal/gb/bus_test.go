package gb

import "testing"

func newTestBus() *Bus {
	rom := make([]byte, 0x8000)
	rom[0x147] = 0x00 // ROM ONLY, no MBC, no RAM banking to worry about
	cart, err := NewCartridge(rom, nil)
	if err != nil {
		panic(err)
	}
	return &Bus{Cart: cart}
}

func TestBusRoundTrip(t *testing.T) {
	b := newTestBus()

	regions := []struct {
		name string
		addr uint16
	}{
		{"VRAM", 0x8000},
		{"WRAM", 0xC000},
		{"OAM", 0xFE00},
		{"IO", 0xFF50}, // a plain passthrough IO register (0xFF00/0xFF10-0xFF3F/0xFF41/0xFF44 are special-cased)
		{"HRAM", 0xFF80},
		{"IE", 0xFFFF},
	}

	for _, r := range regions {
		want := byte(0x42)
		b.Write(r.addr, want)
		if got := b.Read(r.addr); got != want {
			t.Errorf("%s (0x%04X): got 0x%02X, want 0x%02X", r.name, r.addr, got, want)
		}
	}
}

func TestBusEchoMirrorsWRAM(t *testing.T) {
	b := newTestBus()

	b.Write(0xC000, 0x11)
	if got := b.Read(0xE000); got != 0x11 {
		t.Errorf("0xE000 should mirror 0xC000: got 0x%02X, want 0x11", got)
	}

	b.Write(0xE001, 0x22)
	if got := b.Read(0xC001); got != 0x22 {
		t.Errorf("0xC001 should mirror 0xE001: got 0x%02X, want 0x22", got)
	}
}

func TestBusUnusableReadsFF(t *testing.T) {
	b := newTestBus()
	if got := b.Read(0xFEA0); got != 0xFF {
		t.Errorf("unusable region: got 0x%02X, want 0xFF", got)
	}
}
