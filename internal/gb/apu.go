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

// tickAPU advances the APU by the given number of T-cycles. Stubbed for now
// (see PLAN.md's "Explicitly deferred" list) -- called from Bus.Tick
// alongside the timer and PPU so it stays in lockstep once implemented.
func (b *Bus) tickAPU(cycles int) {
}
