package gb

import "sort"

// I/O register offsets (within Bus.IO, i.e. addr-0xFF00) for the PPU.
const (
	ioLCDC = 0x40
	ioSTAT = 0x41
	ioSCY  = 0x42
	ioSCX  = 0x43
	ioLY   = 0x44
	ioLYC  = 0x45
	ioBGP  = 0x47
	ioOBP0 = 0x48
	ioOBP1 = 0x49
	ioWY   = 0x4A
	ioWX   = 0x4B
)

// STAT mode values (bits 0-1).
const (
	modeHBlank   = 0
	modeVBlank   = 1
	modeOAM      = 2
	modeTransfer = 3
)

// Dot (T-cycle) counts for a scanline-based renderer: fixed-length mode 3
// rather than the real hardware's sprite/window-dependent 172-289 range,
// per PLAN.md's explicit allowance ("don't try to do full pixel-FIFO
// accuracy yet"). The three still sum to a real scanline's 456 dots.
const (
	dotsOAM      = 80
	dotsTransfer = 172
	dotsHBlank   = 204
	dotsPerLine  = dotsOAM + dotsTransfer + dotsHBlank // 456

	linesVisible = 144 // 0-143 are drawn; 144-153 are VBlank
	linesTotal   = 154
)

const (
	ScreenW = 160
	ScreenH = 144
)

// setSTATMode updates STAT's mode bits (0-1) without disturbing the
// interrupt-enable bits (3-6) or the LYC-coincidence flag (2).
func (b *Bus) setSTATMode(mode byte) {
	b.IO[ioSTAT] = (b.IO[ioSTAT] &^ 0x03) | mode
}

// updateLYC recomputes the STAT coincidence flag (bit 2) after LY changes,
// firing the STAT interrupt on the rising edge if LYC-interrupt (bit 6) is
// enabled. Real hardware also re-checks on a mid-line LYC write; that's not
// modeled here (same class of documented simplification as the timer's
// TIMA-reload-write quirk).
func (b *Bus) updateLYC() {
	match := b.IO[ioLY] == b.IO[ioLYC]
	wasSet := b.IO[ioSTAT]&0x04 != 0

	if match {
		b.IO[ioSTAT] |= 0x04
	} else {
		b.IO[ioSTAT] &^= 0x04
	}

	if match && !wasSet && b.IO[ioSTAT]&0x40 != 0 {
		b.IO[ioIF] |= 0x02 // STAT interrupt
	}
}

// tickPPU advances the PPU's dot counter and OAM/Transfer/HBlank/VBlank
// mode state machine by the given number of T-cycles, rendering a
// scanline into Framebuffer at the end of each line's Transfer mode and
// requesting VBlank/STAT interrupts at the documented transition points.
//
// Called from Bus.Tick (timer.go) alongside the timer, so the PPU advances
// in lockstep with the CPU's per-M-cycle ticking -- same reasoning as the
// timer: a debugger stepping the whole machine one instruction at a time
// still sees correct PPU state, not just correct totals.
func (b *Bus) tickPPU(cycles int) {
	if b.IO[ioLCDC]&0x80 == 0 { // LCD off: PPU idle, state frozen
		return
	}

	for i := 0; i < cycles; i++ {
		b.ppuDots++
		mode := b.IO[ioSTAT] & 0x03

		switch mode {
		case modeOAM:
			if b.ppuDots == dotsOAM {
				b.setSTATMode(modeTransfer)
			}

		case modeTransfer:
			if b.ppuDots == dotsOAM+dotsTransfer {
				b.renderScanline(b.IO[ioLY])
				b.setSTATMode(modeHBlank)
				if b.IO[ioSTAT]&0x08 != 0 {
					b.IO[ioIF] |= 0x02
				}
			}

		case modeHBlank, modeVBlank:
			if b.ppuDots == dotsPerLine {
				b.ppuDots = 0

				ly := b.IO[ioLY] + 1
				if ly == linesTotal {
					ly = 0
					b.windowLine = 0
				}
				b.IO[ioLY] = ly
				b.updateLYC()

				switch {
				case ly == linesVisible:
					b.setSTATMode(modeVBlank)
					b.IO[ioIF] |= 0x01 // VBlank fires unconditionally
					if b.IO[ioSTAT]&0x10 != 0 {
						b.IO[ioIF] |= 0x02
					}
				case ly < linesVisible:
					b.setSTATMode(modeOAM)
					if b.IO[ioSTAT]&0x20 != 0 {
						b.IO[ioIF] |= 0x02
					}
				}
				// else: still inside VBlank (ly in 145-153), mode unchanged.
			}
		}
	}
}

// renderScanline fills Framebuffer's row `ly` with background/window/sprite
// pixels: a fixed per-line compositing pass (background, then window, then
// sprites), not a pixel-FIFO -- PLAN.md explicitly allows this for a
// scanline-based renderer.
func (b *Bus) renderScanline(ly byte) {
	if ly >= ScreenH {
		return
	}

	var shade [ScreenW]byte   // final post-palette shade (0-3) per pixel
	var colorID [ScreenW]byte // raw BG/window color ID (0-3), pre-palette -- needed for sprite priority

	lcdc := b.IO[ioLCDC]
	if lcdc&0x01 != 0 { // BG/window enable; off draws neither (screen shows shade 0)
		b.renderBackground(ly, shade[:], colorID[:])
		b.renderWindow(ly, shade[:], colorID[:])
	}
	if lcdc&0x02 != 0 { // OBJ (sprite) enable
		b.renderSprites(ly, shade[:], colorID[:])
	}

	copy(b.Framebuffer[int(ly)*ScreenW:int(ly)*ScreenW+ScreenW], shade[:])
}

// tilePixelColorID returns the raw 2-bit color ID (0-3) of pixel (px,py)
// within an 8x8 tile, looking up the two bitplane bytes for row py and
// combining them per the standard GB tile format. Sprites always pass
// signedAddressing=false (they're unsigned-only regardless of LCDC bit4);
// BG/window pass it per LCDC bit4.
func (b *Bus) tilePixelColorID(tileIndex byte, px, py int, signedAddressing bool) byte {
	var tileAddr uint16
	if signedAddressing {
		tileAddr = uint16(int32(0x9000) + int32(int8(tileIndex))*16)
	} else {
		tileAddr = 0x8000 + uint16(tileIndex)*16
	}

	rowAddr := tileAddr + uint16(py)*2
	lo := b.VRAM[rowAddr-0x8000]
	hi := b.VRAM[rowAddr+1-0x8000]

	bit := 7 - px
	return ((hi>>uint(bit))&1)<<1 | ((lo >> uint(bit)) & 1)
}

// renderBackground draws the scrolled (SCY/SCX) background layer for
// scanline ly, recording both the post-BGP shade and the raw color ID
// (colorID 0 is what sprite BG-priority checks against).
func (b *Bus) renderBackground(ly byte, shade, colorID []byte) {
	lcdc := b.IO[ioLCDC]
	mapBase := uint16(0x9800)
	if lcdc&0x08 != 0 {
		mapBase = 0x9C00
	}
	signedAddressing := lcdc&0x10 == 0
	bgp := b.IO[ioBGP]

	srcY := (int(b.IO[ioSCY]) + int(ly)) & 0xFF
	tileRow := srcY / 8
	py := srcY % 8

	for x := 0; x < ScreenW; x++ {
		srcX := (int(b.IO[ioSCX]) + x) & 0xFF
		tileCol := srcX / 8
		px := srcX % 8

		tileIndex := b.VRAM[mapBase+uint16(tileRow*32+tileCol)-0x8000]
		cid := b.tilePixelColorID(tileIndex, px, py, signedAddressing)

		colorID[x] = cid
		shade[x] = (bgp >> (cid * 2)) & 0x3
	}
}

// renderWindow overlays the window layer (its own tile map, unscrolled by
// SCY/SCX, positioned by WY/WX) where LCDC bit5 enables it and WY<=ly. It
// tracks its own internal line counter (b.windowLine), advancing only on
// lines it actually draws, matching real hardware's window-fetcher
// behavior when a game toggles the window on/off mid-frame.
func (b *Bus) renderWindow(ly byte, shade, colorID []byte) {
	lcdc := b.IO[ioLCDC]
	if lcdc&0x20 == 0 {
		return
	}
	if ly < b.IO[ioWY] {
		return
	}

	wx := int(b.IO[ioWX]) - 7
	if wx >= ScreenW {
		return
	}

	mapBase := uint16(0x9800)
	if lcdc&0x40 != 0 {
		mapBase = 0x9C00
	}
	signedAddressing := lcdc&0x10 == 0
	bgp := b.IO[ioBGP]

	winY := b.windowLine
	tileRow := winY / 8
	py := winY % 8

	drew := false
	for x := 0; x < ScreenW; x++ {
		wPixelX := x - wx
		if wPixelX < 0 {
			continue
		}
		tileCol := wPixelX / 8
		px := wPixelX % 8

		tileIndex := b.VRAM[mapBase+uint16(tileRow*32+tileCol)-0x8000]
		cid := b.tilePixelColorID(tileIndex, px, py, signedAddressing)

		colorID[x] = cid
		shade[x] = (bgp >> (cid * 2)) & 0x3
		drew = true
	}

	if drew {
		b.windowLine++
	}
}

// oamSprite is one OAM entry selected as visible on the scanline being
// rendered, plus its OAM index (needed for the same-X priority tiebreak).
type oamSprite struct {
	y, x, tile, attr byte
	oamIndex         int
}

// renderSprites overlays up to 10 sprites (OAM order, real hardware's
// per-scanline limit) onto the row already holding background/window
// pixels, respecting X-then-OAM-index priority between sprites and each
// sprite's BG-priority attribute bit.
func (b *Bus) renderSprites(ly byte, shade, colorID []byte) {
	lcdc := b.IO[ioLCDC]
	height := 8
	if lcdc&0x04 != 0 {
		height = 16
	}

	var visible []oamSprite
	for i := 0; i < 40 && len(visible) < 10; i++ {
		base := i * 4
		y := b.OAM[base]
		screenY := int(y) - 16
		if int(ly) < screenY || int(ly) >= screenY+height {
			continue
		}
		visible = append(visible, oamSprite{
			y: y, x: b.OAM[base+1], tile: b.OAM[base+2], attr: b.OAM[base+3],
			oamIndex: i,
		})
	}

	// Draw lowest-priority (highest X, then highest OAM index) first, so
	// higher-priority sprites are painted last and win overlaps.
	sort.SliceStable(visible, func(i, j int) bool {
		if visible[i].x != visible[j].x {
			return visible[i].x > visible[j].x
		}
		return visible[i].oamIndex > visible[j].oamIndex
	})

	for _, s := range visible {
		screenY := int(s.y) - 16
		row := int(ly) - screenY
		if s.attr&0x40 != 0 { // Y flip
			row = height - 1 - row
		}

		tileIndex := s.tile
		if height == 16 {
			if row < 8 {
				tileIndex = s.tile &^ 0x01
			} else {
				tileIndex = s.tile | 0x01
				row -= 8
			}
		}

		screenX := int(s.x) - 8
		useOBP1 := s.attr&0x10 != 0
		bgPriority := s.attr&0x80 != 0
		xFlip := s.attr&0x20 != 0

		pal := b.IO[ioOBP0]
		if useOBP1 {
			pal = b.IO[ioOBP1]
		}

		for col := 0; col < 8; col++ {
			x := screenX + col
			if x < 0 || x >= ScreenW {
				continue
			}
			px := col
			if xFlip {
				px = 7 - col
			}

			cid := b.tilePixelColorID(tileIndex, px, row, false)
			if cid == 0 {
				continue // sprite color 0 is always transparent
			}
			if bgPriority && colorID[x] != 0 {
				continue // BG/window opaque pixel wins
			}

			shade[x] = (pal >> (cid * 2)) & 0x3
		}
	}
}
