package gb

// Bus is the Game Boy's 16-bit memory map. The CPU (and everything else)
// only ever reads/writes through here — it never touches Cart/VRAM/WRAM/etc
// directly, so this is the one place that knows how addresses route.
type Bus struct {
	Cart *Cartridge

	VRAM [0x2000]byte // 0x8000-0x9FFF
	WRAM [0x2000]byte // 0xC000-0xDFFF, mirrored at 0xE000-0xFDFF
	OAM  [0xA0]byte   // 0xFE00-0xFE9F
	IO   [0x80]byte   // 0xFF00-0xFF7F
	HRAM [0x7F]byte   // 0xFF80-0xFFFE
	IE   byte         // 0xFFFF

	// Timer state (see timer.go). divCounter is the free-running 16-bit
	// counter DIV is the high byte of; timaOverflow/timaOverflowCycles
	// track the delayed TMA-reload-plus-interrupt after TIMA overflows.
	divCounter         uint16
	timaOverflow       bool
	timaOverflowCycles int

	// PPU state (see ppu.go). ppuDots is the dot (T-cycle) position within
	// the current scanline. Framebuffer holds one 2-bit shade index per
	// pixel (160x144, row-major); a full frame is ready when LY reaches
	// 144 (VBlank interrupt fires the same cycle).
	ppuDots     int
	windowLine  int // internal window line counter; only advances on lines the window actually drew
	Framebuffer [ScreenW * ScreenH]byte

	// Joypad state (see joypad.go), driven by SetButton.
	joypad joypadState

	// APU state (see apu.go). waveRAM is channel 3's 32x4-bit sample table
	// (0xFF30-0xFF3F); it's always readable/writable regardless of power
	// state, so it isn't gated through the register read/write masks.
	apuPowered         bool
	apuFrameSeqCounter int
	apuFrameSeqStep    int
	apuCh1             squareChannel
	apuCh2             squareChannel
	apuCh3             waveChannel
	apuCh4             noiseChannel
	waveRAM            [16]byte
	apuSampleAcc       int
	apuAudioBuf        []float32 // interleaved L,R; drained by DrainAudio
}

func (b *Bus) Read(addr uint16) byte {
	switch {
	case addr < 0x8000: // ROM, banked
		return b.Cart.Read(addr)
	case addr < 0xA000:
		return b.VRAM[addr-0x8000]
	case addr < 0xC000: // cartridge RAM, banked
		return b.Cart.Read(addr)
	case addr < 0xE000:
		return b.WRAM[addr-0xC000]
	case addr < 0xFE00: // echo of 0xC000-0xDDFF
		return b.WRAM[addr-0xE000]
	case addr < 0xFEA0:
		return b.OAM[addr-0xFE00]
	case addr < 0xFF00: // unusable
		return 0xFF
	case addr == 0xFF00: // P1/JOYP: computed from select bits + held buttons
		return b.readP1()
	case addr >= 0xFF10 && addr <= 0xFF2F: // NR10-NR52 + unused gaps, OR-masked on read
		return b.readAPURegister(byte(addr - 0xFF00))
	case addr >= 0xFF30 && addr <= 0xFF3F: // wave RAM
		return b.waveRAM[addr-0xFF30]
	case addr < 0xFF80:
		return b.IO[addr-0xFF00]
	case addr < 0xFFFF:
		return b.HRAM[addr-0xFF80]
	default: // 0xFFFF
		return b.IE
	}
}

func (b *Bus) Write(addr uint16, value byte) {
	switch {
	case addr < 0x8000:
		b.Cart.Write(addr, value)
	case addr < 0xA000:
		b.VRAM[addr-0x8000] = value
	case addr < 0xC000:
		b.Cart.Write(addr, value)
	case addr < 0xE000:
		b.WRAM[addr-0xC000] = value
	case addr < 0xFE00:
		b.WRAM[addr-0xE000] = value
	case addr < 0xFEA0:
		b.OAM[addr-0xFE00] = value
	case addr < 0xFF00: // unusable
		return
	case addr == 0xFF00: // P1/JOYP: only the select bits (4-5) are writable
		b.IO[ioP1] = value & 0x30
	case addr >= 0xFF10 && addr <= 0xFF2F: // NR10-NR52 + unused gaps
		b.writeAPURegister(byte(addr-0xFF00), value)
	case addr >= 0xFF30 && addr <= 0xFF3F: // wave RAM
		b.waveRAM[addr-0xFF30] = value
	case addr == 0xFF04: // DIV: any write resets the counter to 0
		b.resetDIV()
	case addr == 0xFF41: // STAT: bits 0-2 are PPU-owned, bit 7 always reads 1
		b.IO[ioSTAT] = 0x80 | (b.IO[ioSTAT] & 0x07) | (value & 0x78)
	case addr == 0xFF44: // LY: read-only, writes ignored
		return
	case addr < 0xFF80:
		b.IO[addr-0xFF00] = value
	case addr < 0xFFFF:
		b.HRAM[addr-0xFF80] = value
	default: // 0xFFFF
		b.IE = value
	}
}
