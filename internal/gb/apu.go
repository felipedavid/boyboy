package gb

// I/O register offsets (within Bus.IO, i.e. addr-0xFF00) for the APU.
const (
	ioNR10 = 0x10 // Channel 1 sweep
	ioNR11 = 0x11 // Channel 1 length/duty
	ioNR12 = 0x12 // Channel 1 volume envelope
	ioNR13 = 0x13 // Channel 1 frequency lo
	ioNR14 = 0x14 // Channel 1 frequency hi / control

	ioNR21 = 0x16 // Channel 2 length/duty
	ioNR22 = 0x17 // Channel 2 volume envelope
	ioNR23 = 0x18 // Channel 2 frequency lo
	ioNR24 = 0x19 // Channel 2 frequency hi / control

	ioNR30 = 0x1A // Channel 3 DAC enable
	ioNR31 = 0x1B // Channel 3 length
	ioNR32 = 0x1C // Channel 3 output level
	ioNR33 = 0x1D // Channel 3 frequency lo
	ioNR34 = 0x1E // Channel 3 frequency hi / control

	ioNR41 = 0x20 // Channel 4 length
	ioNR42 = 0x21 // Channel 4 volume envelope
	ioNR43 = 0x22 // Channel 4 frequency/randomness
	ioNR44 = 0x23 // Channel 4 control

	ioNR50 = 0x24 // Master volume / VIN panning
	ioNR51 = 0x25 // Sound panning
	ioNR52 = 0x26 // Sound on/off

	ioWaveRAMStart = 0x30 // 0xFF30-0xFF3F, 16 bytes / 32 4-bit samples
	ioWaveRAMEnd   = 0x3F
)

const (
	cpuClockHz    = 4194304
	apuSampleRate = 44100
)

// tickAPU advances the APU by the given number of T-cycles: channel
// frequency timers, the 512Hz frame sequencer (length/envelope/sweep)
// while powered, and -- regardless of power state, so the output stream
// never starves -- a fixed-point accumulator that emits a mixed L/R sample
// into apuAudioBuf whenever enough T-cycles have elapsed for one
// apuSampleRate tick (Bresenham-style resampling, same lockstep-with-CPU
// philosophy as the timer/PPU).
//
// The frame sequencer is driven by bit 12 of the *same* free-running
// divCounter DIV is the high byte of (falling edge = 8192 T-cycles = 512Hz),
// not an independent counter -- real hardware's next sequencer edge is
// always at a fixed DIV-relative phase, unaffected by when NR52 power was
// last toggled. Bus.Tick already advanced divCounter through this call's
// `cycles` T-cycles before calling here, so this reconstructs that same
// trajectory from its ending value to detect the edges (equivalent to
// hooking in during the original loop, without touching timer.go).
func (b *Bus) tickAPU(cycles int) {
	div := b.divCounter - uint16(cycles)

	for i := 0; i < cycles; i++ {
		if b.apuPowered {
			b.apuCh1.tick()
			b.apuCh2.tick()
			b.apuCh3.tick(&b.waveRAM)
			b.apuCh4.tick()
		}

		oldDiv := div
		div++
		if b.apuPowered && oldDiv&0x1000 != 0 && div&0x1000 == 0 {
			b.stepFrameSequencer()
		}

		b.apuSampleAcc += apuSampleRate
		if b.apuSampleAcc >= cpuClockHz {
			b.apuSampleAcc -= cpuClockHz
			l, r := b.mix()
			// raylib-go v0.60.1's generic UpdateAudioStream passes len(data)
			// straight through as the C frameCount, which raudio.c then
			// multiplies by the stream's channel count to size its memcpy --
			// so a stereo interleaved slice makes it read/consume exactly
			// 2x too much per push (silent OOB read, and playback runs at
			// half real-time speed). Output mono to sidestep that binding
			// bug entirely rather than fight it from the caller side.
			b.apuAudioBuf = append(b.apuAudioBuf, (l+r)/2)
		}
	}
}

// stepFrameSequencer applies the DMG's fixed 8-step schedule: length at
// 256Hz (every step here), sweep at 128Hz (every other length step),
// envelope at 64Hz (once per full cycle).
func (b *Bus) stepFrameSequencer() {
	switch b.apuFrameSeqStep {
	case 0, 4:
		b.apuCh1.stepLength()
		b.apuCh2.stepLength()
		b.apuCh3.stepLength()
		b.apuCh4.stepLength()
	case 2, 6:
		b.apuCh1.stepLength()
		b.apuCh2.stepLength()
		b.apuCh3.stepLength()
		b.apuCh4.stepLength()
		b.apuCh1.stepSweep()
	case 7:
		b.apuCh1.stepEnvelope()
		b.apuCh2.stepEnvelope()
		b.apuCh4.stepEnvelope()
	}
	b.apuFrameSeqStep = (b.apuFrameSeqStep + 1) % 8
}

// mix combines the four channels' current digital outputs through their
// DACs, NR51 panning, and NR50 master volume into one L/R analog sample.
func (b *Bus) mix() (left, right float32) {
	if !b.apuPowered {
		return 0, 0
	}

	out1 := dacOutput(b.apuCh1.output(), b.apuCh1.dacOn)
	out2 := dacOutput(b.apuCh2.output(), b.apuCh2.dacOn)
	out3 := dacOutput(b.apuCh3.output(&b.waveRAM), b.apuCh3.dacOn)
	out4 := dacOutput(b.apuCh4.output(), b.apuCh4.dacOn)

	nr51 := b.IO[ioNR51]
	var l, r float32
	if nr51&0x10 != 0 {
		l += out1
	}
	if nr51&0x20 != 0 {
		l += out2
	}
	if nr51&0x40 != 0 {
		l += out3
	}
	if nr51&0x80 != 0 {
		l += out4
	}
	if nr51&0x01 != 0 {
		r += out1
	}
	if nr51&0x02 != 0 {
		r += out2
	}
	if nr51&0x04 != 0 {
		r += out3
	}
	if nr51&0x08 != 0 {
		r += out4
	}

	nr50 := b.IO[ioNR50]
	leftVol := float32((nr50>>4)&0x07+1) / 8
	rightVol := float32(nr50&0x07+1) / 8

	return clampSample(l / 4 * leftVol), clampSample(r / 4 * rightVol)
}

func dacOutput(digital byte, dacOn bool) float32 {
	if !dacOn {
		return 0
	}
	return float32(digital)/7.5 - 1.0
}

func clampSample(v float32) float32 {
	switch {
	case v > 1:
		return 1
	case v < -1:
		return -1
	default:
		return v
	}
}

// waveRAMIndex resolves a CPU access to 0xFF30-0xFF3F to the byte index
// actually touched. While channel 3 is enabled, real hardware redirects
// any access to the byte the waveform generator is currently reading
// instead of the requested address (only correct if the access happens to
// land exactly when channel 3 itself reads that byte -- this is a known
// simplification, not full per-T-cycle accuracy; see dmg_sound
// 09/10/12-wave-*-while-on, which need that exact timing).
func (b *Bus) waveRAMIndex(addr uint16) uint16 {
	if b.apuCh3.enabled {
		return uint16(b.apuCh3.position / 2)
	}
	return addr - 0xFF30
}

// DrainAudio returns every mono sample generated since the last call and
// resets the internal buffer, mirroring how Bus.Framebuffer is polled once
// per video frame -- just for audio. Mono, not stereo -- see the comment in
// tickAPU on why.
func (b *Bus) DrainAudio() []float32 {
	buf := b.apuAudioBuf
	b.apuAudioBuf = nil
	return buf
}

// readAPURegister applies the fixed OR-masks real hardware always reports
// regardless of what was last written (write-only registers read all 1s;
// several others have unused bits pinned high). This is exactly what
// Blargg's dmg_sound 01-registers test checks byte-for-byte.
func (b *Bus) readAPURegister(reg byte) byte {
	switch reg {
	case ioNR10:
		return b.IO[reg] | 0x80
	case ioNR11:
		return b.IO[reg] | 0x3F
	case ioNR12:
		return b.IO[reg]
	case ioNR13:
		return 0xFF
	case ioNR14:
		return b.IO[reg] | 0xBF
	case ioNR21:
		return b.IO[reg] | 0x3F
	case ioNR22:
		return b.IO[reg]
	case ioNR23:
		return 0xFF
	case ioNR24:
		return b.IO[reg] | 0xBF
	case ioNR30:
		return b.IO[reg] | 0x7F
	case ioNR31:
		return 0xFF
	case ioNR32:
		return b.IO[reg] | 0x9F
	case ioNR33:
		return 0xFF
	case ioNR34:
		return b.IO[reg] | 0xBF
	case ioNR41:
		return 0xFF
	case ioNR42:
		return b.IO[reg]
	case ioNR43:
		return b.IO[reg]
	case ioNR44:
		return b.IO[reg] | 0xBF
	case ioNR50:
		return b.IO[reg]
	case ioNR51:
		return b.IO[reg]
	case ioNR52:
		return b.readNR52()
	default: // unused: 0xFF15, 0xFF1F, 0xFF27-0xFF2F always read 0xFF
		return 0xFF
	}
}

func (b *Bus) readNR52() byte {
	v := byte(0x70)
	if b.apuPowered {
		v |= 0x80
	}
	if b.apuCh1.enabled {
		v |= 0x01
	}
	if b.apuCh2.enabled {
		v |= 0x02
	}
	if b.apuCh3.enabled {
		v |= 0x04
	}
	if b.apuCh4.enabled {
		v |= 0x08
	}
	return v
}

// writeAPURegister handles the NR10-NR52 write side, including the DMG
// power-off gating: while the APU is off, writes to NR10-NR51 are ignored
// *except* the length-data bits of NRx1 -- length counters keep running
// and stay programmable even with the APU powered down on DMG (unlike
// CGB). NR52 itself is always writable so a game can power back on.
func (b *Bus) writeAPURegister(reg byte, value byte) {
	if reg == ioNR52 {
		b.writeNR52(value)
		return
	}

	if !b.apuPowered {
		switch reg {
		case ioNR11:
			b.apuCh1.lengthCounter = 64 - int(value&0x3F)
		case ioNR21:
			b.apuCh2.lengthCounter = 64 - int(value&0x3F)
		case ioNR31:
			b.apuCh3.lengthCounter = 256 - int(value)
		case ioNR41:
			b.apuCh4.lengthCounter = 64 - int(value&0x3F)
		}
		return
	}

	b.IO[reg] = value

	switch reg {
	case ioNR10:
		newDirection := value&0x08 != 0
		if b.apuCh1.sweepDirection && !newDirection && b.apuCh1.sweepNegateCalc {
			b.apuCh1.enabled = false
		}
		b.apuCh1.sweepPace = (value >> 4) & 0x07
		b.apuCh1.sweepDirection = newDirection
		b.apuCh1.sweepShift = value & 0x07
	case ioNR11:
		b.apuCh1.duty = value >> 6
		b.apuCh1.lengthCounter = 64 - int(value&0x3F)
	case ioNR12:
		b.apuCh1.envelopeInitial = value >> 4
		b.apuCh1.envelopeDirection = value&0x08 != 0
		b.apuCh1.envelopePace = value & 0x07
		b.apuCh1.dacOn = value&0xF8 != 0
		if !b.apuCh1.dacOn {
			b.apuCh1.enabled = false
		}
	case ioNR13:
		b.apuCh1.freq = (b.apuCh1.freq & 0x0700) | uint16(value)
	case ioNR14:
		b.apuCh1.freq = (b.apuCh1.freq & 0x00FF) | (uint16(value&0x07) << 8)
		b.applyLengthEnable(&b.apuCh1.lengthEnabled, &b.apuCh1.lengthCounter, &b.apuCh1.enabled, value&0x40 != 0)
		if value&0x80 != 0 {
			b.apuCh1.trigger(b.apuFrameSeqStep%2 == 1)
		}

	case ioNR21:
		b.apuCh2.duty = value >> 6
		b.apuCh2.lengthCounter = 64 - int(value&0x3F)
	case ioNR22:
		b.apuCh2.envelopeInitial = value >> 4
		b.apuCh2.envelopeDirection = value&0x08 != 0
		b.apuCh2.envelopePace = value & 0x07
		b.apuCh2.dacOn = value&0xF8 != 0
		if !b.apuCh2.dacOn {
			b.apuCh2.enabled = false
		}
	case ioNR23:
		b.apuCh2.freq = (b.apuCh2.freq & 0x0700) | uint16(value)
	case ioNR24:
		b.apuCh2.freq = (b.apuCh2.freq & 0x00FF) | (uint16(value&0x07) << 8)
		b.applyLengthEnable(&b.apuCh2.lengthEnabled, &b.apuCh2.lengthCounter, &b.apuCh2.enabled, value&0x40 != 0)
		if value&0x80 != 0 {
			b.apuCh2.trigger(b.apuFrameSeqStep%2 == 1)
		}

	case ioNR30:
		b.apuCh3.dacOn = value&0x80 != 0
		if !b.apuCh3.dacOn {
			b.apuCh3.enabled = false
		}
	case ioNR31:
		b.apuCh3.lengthCounter = 256 - int(value)
	case ioNR32:
		b.apuCh3.outputLevel = (value >> 5) & 0x03
	case ioNR33:
		b.apuCh3.freq = (b.apuCh3.freq & 0x0700) | uint16(value)
	case ioNR34:
		b.apuCh3.freq = (b.apuCh3.freq & 0x00FF) | (uint16(value&0x07) << 8)
		b.applyLengthEnable(&b.apuCh3.lengthEnabled, &b.apuCh3.lengthCounter, &b.apuCh3.enabled, value&0x40 != 0)
		if value&0x80 != 0 {
			b.apuCh3.trigger(b.apuFrameSeqStep%2 == 1)
		}

	case ioNR41:
		b.apuCh4.lengthCounter = 64 - int(value&0x3F)
	case ioNR42:
		b.apuCh4.envelopeInitial = value >> 4
		b.apuCh4.envelopeDirection = value&0x08 != 0
		b.apuCh4.envelopePace = value & 0x07
		b.apuCh4.dacOn = value&0xF8 != 0
		if !b.apuCh4.dacOn {
			b.apuCh4.enabled = false
		}
	case ioNR43:
		b.apuCh4.shift = value >> 4
		b.apuCh4.widthMode = value&0x08 != 0
		b.apuCh4.divisorCode = value & 0x07
	case ioNR44:
		b.applyLengthEnable(&b.apuCh4.lengthEnabled, &b.apuCh4.lengthCounter, &b.apuCh4.enabled, value&0x40 != 0)
		if value&0x80 != 0 {
			b.apuCh4.trigger(b.apuFrameSeqStep%2 == 1)
		}
	}
}

// applyLengthEnable sets a channel's length-enable flag and reproduces the
// real hardware's "extra length clock" quirk: if length-enable transitions
// 0->1 while the frame sequencer's *next* step won't naturally clock length
// (an odd step), the length counter is clocked immediately, potentially
// disabling the channel right there (see dmg_sound 03-trigger).
func (b *Bus) applyLengthEnable(lengthEnabled *bool, lengthCounter *int, enabled *bool, newEnabled bool) {
	prevEnabled := *lengthEnabled
	*lengthEnabled = newEnabled
	if !prevEnabled && newEnabled && b.apuFrameSeqStep%2 == 1 && *lengthCounter > 0 {
		*lengthCounter--
		if *lengthCounter == 0 {
			*enabled = false
		}
	}
}

// writeNR52 handles the APU power switch. Powering off zeroes NR10-NR51
// (and silences/disarms every channel's register-driven state) but leaves
// length counters running, per the DMG quirk 08-len-ctr-during-power
// checks. Powering on resets the frame sequencer phase; channels stay
// disabled until explicitly triggered again.
func (b *Bus) writeNR52(value byte) {
	on := value&0x80 != 0

	if b.apuPowered && !on {
		for reg := byte(ioNR10); reg <= ioNR51; reg++ {
			b.IO[reg] = 0
		}
		b.apuCh1.powerOff()
		b.apuCh2.powerOff()
		b.apuCh3.powerOff()
		b.apuCh4.powerOff()
	}

	if !b.apuPowered && on {
		b.apuFrameSeqStep = 0
	}

	b.apuPowered = on
}

// squareDuty holds the 8-step waveform (1=high, 0=low) for each of the
// four duty-cycle settings (12.5%, 25%, 50%, 75%).
var squareDuty = [4][8]byte{
	{0, 0, 0, 0, 0, 0, 0, 1},
	{1, 0, 0, 0, 0, 0, 0, 1},
	{1, 0, 0, 0, 0, 1, 1, 1},
	{0, 1, 1, 1, 1, 1, 1, 0},
}

// squareChannel implements channels 1 and 2 (channel 2 just never uses the
// sweep fields/methods -- NR20 doesn't exist on real hardware either).
type squareChannel struct {
	enabled bool
	dacOn   bool

	duty     byte
	dutyStep int

	freq      uint16
	freqTimer int

	lengthCounter int
	lengthEnabled bool

	volume            byte
	envelopeInitial   byte
	envelopeDirection bool
	envelopePace      byte
	envelopeTimer     byte

	sweepEnabled    bool
	sweepShadowFreq uint16
	sweepTimer      byte
	sweepPace       byte
	sweepDirection  bool
	sweepShift      byte
	sweepNegateCalc bool // a decrease-mode sweep calc has run since the last trigger
}

func squarePeriod(freq uint16) int { return (2048 - int(freq)) * 4 }

func (c *squareChannel) tick() {
	c.freqTimer--
	if c.freqTimer <= 0 {
		c.freqTimer = squarePeriod(c.freq)
		c.dutyStep = (c.dutyStep + 1) % 8
	}
}

func (c *squareChannel) output() byte {
	if !c.enabled || !c.dacOn {
		return 0
	}
	return squareDuty[c.duty][c.dutyStep] * c.volume
}

func (c *squareChannel) stepLength() {
	if c.lengthEnabled && c.lengthCounter > 0 {
		c.lengthCounter--
		if c.lengthCounter == 0 {
			c.enabled = false
		}
	}
}

func (c *squareChannel) stepEnvelope() {
	if c.envelopePace == 0 {
		return
	}
	if c.envelopeTimer > 0 {
		c.envelopeTimer--
	}
	if c.envelopeTimer == 0 {
		c.envelopeTimer = c.envelopePace
		switch {
		case c.envelopeDirection && c.volume < 15:
			c.volume++
		case !c.envelopeDirection && c.volume > 0:
			c.volume--
		}
	}
}

// sweepTarget computes the swept frequency; used both for the periodic
// sweep step and the extra overflow check real hardware does immediately
// after writing a shifted frequency back (see 06-overflow-on-trigger).
func sweepTarget(freq uint16, decrease bool, shift byte) uint16 {
	delta := freq >> shift
	if decrease {
		return freq - delta
	}
	return freq + delta
}

// sweepCalc wraps sweepTarget and records that a decrease-mode calculation
// happened, since clearing the negate bit after one (until the next
// trigger) disables the channel outright -- see 05-sweep-details.
func (c *squareChannel) sweepCalc() uint16 {
	if c.sweepDirection {
		c.sweepNegateCalc = true
	}
	return sweepTarget(c.sweepShadowFreq, c.sweepDirection, c.sweepShift)
}

// stepSweep is only meaningful for channel 1; channel 2's sweepPace/shift
// stay zero forever since nothing ever writes NR20 (it doesn't exist), so
// this is a harmless no-op if called on channel 2.
func (c *squareChannel) stepSweep() {
	if !c.enabled {
		return
	}
	if c.sweepTimer > 0 {
		c.sweepTimer--
	}
	if c.sweepTimer != 0 {
		return
	}
	c.sweepTimer = c.sweepPace
	if c.sweepTimer == 0 {
		c.sweepTimer = 8
	}
	if !c.sweepEnabled || c.sweepPace == 0 {
		return
	}

	newFreq := c.sweepCalc()
	if newFreq > 2047 {
		c.enabled = false
		return
	}
	if c.sweepShift != 0 {
		c.sweepShadowFreq = newFreq
		c.freq = newFreq
		if c.sweepCalc() > 2047 {
			c.enabled = false
		}
	}
}

func (c *squareChannel) trigger(extraLengthClock bool) {
	c.enabled = c.dacOn
	c.freqTimer = squarePeriod(c.freq)
	c.envelopeTimer = c.envelopePace
	c.volume = c.envelopeInitial
	if c.lengthCounter == 0 {
		c.lengthCounter = 64
		if c.lengthEnabled && extraLengthClock {
			c.lengthCounter--
		}
	}

	c.sweepShadowFreq = c.freq
	c.sweepTimer = c.sweepPace
	if c.sweepTimer == 0 {
		c.sweepTimer = 8
	}
	c.sweepEnabled = c.sweepPace != 0 || c.sweepShift != 0
	c.sweepNegateCalc = false
	if c.sweepShift != 0 && c.sweepCalc() > 2047 {
		c.enabled = false
	}
}

func (c *squareChannel) powerOff() {
	lengthCounter, lengthEnabled := c.lengthCounter, c.lengthEnabled
	*c = squareChannel{}
	c.lengthCounter, c.lengthEnabled = lengthCounter, lengthEnabled
}

// waveChannel implements channel 3 (32x4-bit user-defined waveform).
type waveChannel struct {
	enabled bool
	dacOn   bool

	freq      uint16
	freqTimer int
	position  int

	lengthCounter int
	lengthEnabled bool

	outputLevel byte // 0=mute, 1=100%, 2=50%, 3=25%
}

func wavePeriod(freq uint16) int { return (2048 - int(freq)) * 2 }

func (c *waveChannel) tick(waveRAM *[16]byte) {
	c.freqTimer--
	if c.freqTimer <= 0 {
		c.freqTimer = wavePeriod(c.freq)
		c.position = (c.position + 1) % 32
	}
}

func (c *waveChannel) output(waveRAM *[16]byte) byte {
	if !c.enabled || !c.dacOn || c.outputLevel == 0 {
		return 0
	}
	packed := waveRAM[c.position/2]
	var sample byte
	if c.position%2 == 0 {
		sample = packed >> 4
	} else {
		sample = packed & 0x0F
	}
	return sample >> (c.outputLevel - 1)
}

func (c *waveChannel) stepLength() {
	if c.lengthEnabled && c.lengthCounter > 0 {
		c.lengthCounter--
		if c.lengthCounter == 0 {
			c.enabled = false
		}
	}
}

func (c *waveChannel) trigger(extraLengthClock bool) {
	c.enabled = c.dacOn
	c.freqTimer = wavePeriod(c.freq)
	c.position = 0
	if c.lengthCounter == 0 {
		c.lengthCounter = 256
		if c.lengthEnabled && extraLengthClock {
			c.lengthCounter--
		}
	}
}

func (c *waveChannel) powerOff() {
	lengthCounter, lengthEnabled := c.lengthCounter, c.lengthEnabled
	*c = waveChannel{}
	c.lengthCounter, c.lengthEnabled = lengthCounter, lengthEnabled
}

// noiseChannel implements channel 4 (LFSR-based pseudo-random noise).
type noiseChannel struct {
	enabled bool
	dacOn   bool

	lfsr      uint16
	freqTimer int

	lengthCounter int
	lengthEnabled bool

	volume            byte
	envelopeInitial   byte
	envelopeDirection bool
	envelopePace      byte
	envelopeTimer     byte

	shift       byte
	widthMode   bool // true = 7-bit LFSR, false = 15-bit
	divisorCode byte
}

var noiseDivisors = [8]int{8, 16, 32, 48, 64, 80, 96, 112}

func (c *noiseChannel) period() int { return noiseDivisors[c.divisorCode] << c.shift }

func (c *noiseChannel) tick() {
	c.freqTimer--
	if c.freqTimer <= 0 {
		c.freqTimer = c.period()
		xorBit := (c.lfsr & 1) ^ ((c.lfsr >> 1) & 1)
		c.lfsr >>= 1
		c.lfsr |= xorBit << 14
		if c.widthMode {
			c.lfsr &^= 1 << 6
			c.lfsr |= xorBit << 6
		}
	}
}

func (c *noiseChannel) output() byte {
	if !c.enabled || !c.dacOn || c.lfsr&1 != 0 {
		return 0
	}
	return c.volume
}

func (c *noiseChannel) stepLength() {
	if c.lengthEnabled && c.lengthCounter > 0 {
		c.lengthCounter--
		if c.lengthCounter == 0 {
			c.enabled = false
		}
	}
}

func (c *noiseChannel) stepEnvelope() {
	if c.envelopePace == 0 {
		return
	}
	if c.envelopeTimer > 0 {
		c.envelopeTimer--
	}
	if c.envelopeTimer == 0 {
		c.envelopeTimer = c.envelopePace
		switch {
		case c.envelopeDirection && c.volume < 15:
			c.volume++
		case !c.envelopeDirection && c.volume > 0:
			c.volume--
		}
	}
}

func (c *noiseChannel) trigger(extraLengthClock bool) {
	c.enabled = c.dacOn
	c.lfsr = 0x7FFF
	c.freqTimer = c.period()
	c.envelopeTimer = c.envelopePace
	c.volume = c.envelopeInitial
	if c.lengthCounter == 0 {
		c.lengthCounter = 64
		if c.lengthEnabled && extraLengthClock {
			c.lengthCounter--
		}
	}
}

func (c *noiseChannel) powerOff() {
	lengthCounter, lengthEnabled := c.lengthCounter, c.lengthEnabled
	*c = noiseChannel{}
	c.lengthCounter, c.lengthEnabled = lengthCounter, lengthEnabled
}
