package gb

import "testing"

func TestJoypadSelectAndRead(t *testing.T) {
	b := &Bus{}

	b.SetButton(ButtonRight, true)
	b.SetButton(ButtonA, true)

	b.Write(0xFF00, 0x20) // select direction keys (bit4=0)
	if got := b.Read(0xFF00); got&0x0F != 0x0E {
		t.Errorf("direction select: low nibble = %#04b, want 1110 (Right pressed)", got&0x0F)
	}

	b.Write(0xFF00, 0x10) // select action keys (bit5=0)
	if got := b.Read(0xFF00); got&0x0F != 0x0E {
		t.Errorf("action select: low nibble = %#04b, want 1110 (A pressed)", got&0x0F)
	}

	b.Write(0xFF00, 0x30) // neither group selected
	if got := b.Read(0xFF00); got&0x0F != 0x0F {
		t.Errorf("no select: low nibble = %#04b, want 1111 (nothing reported)", got&0x0F)
	}
}

func TestJoypadInterruptOnPress(t *testing.T) {
	b := &Bus{}
	b.Write(0xFF00, 0x20) // select direction keys

	b.SetButton(ButtonDown, true)
	if b.IO[ioIF]&0x10 == 0 {
		t.Error("pressing a selected button should set IF bit 4 (joypad interrupt)")
	}

	b.IO[ioIF] = 0
	b.SetButton(ButtonDown, false)
	if b.IO[ioIF]&0x10 != 0 {
		t.Error("releasing a button should not request the joypad interrupt")
	}

	b.SetButton(ButtonA, true) // action keys not selected
	if b.IO[ioIF]&0x10 != 0 {
		t.Error("pressing a button in an unselected group should not request the joypad interrupt")
	}
}
