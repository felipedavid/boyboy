package main

import (
	"fmt"
	"os"
)

// Memory Bank Controller
type MBC3 struct {
	ROMBank    byte // 7bit-wide selects which bank to use
	RAMBank    byte
	RAMEnabled bool

	RTCSelected bool // true when 0x4000-0x5FFF last selected an RTC register instead of a RAM bank
	RTCRegister byte // 0x08-0x0C; TODO: not implemented, Pokemon Red doesn't use RTC
}

func batteryBackedTypes() map[CartridgeType]bool {
	return map[CartridgeType]bool{
		CartMBC1RAMBattery:             true,
		CartMBC2Battery:                true,
		CartROMRAMBattery:              true,
		CartMMM01RAMBattery:            true,
		CartMBC3TimerBattery:           true,
		CartMBC3TimerRAMBattery:        true,
		CartMBC3RAMBattery:             true,
		CartMBC5RAMBattery:             true,
		CartMBC5RumbleRAMBattery:       true,
		CartMBC7SensorRumbleRAMBattery: true,
		CartHuC1RAMBattery:             true,
	}
}

type Cartridge struct {
	ROM []byte
	RAM []byte

	Type       CartridgeType
	hasBattery bool

	MBC3
}

// NewCartridge builds a Cartridge from ROM bytes. savedRAM, if non-nil, seeds
// battery-backed RAM (e.g. loaded from a .sav file) and must match the
// cartridge's declared RAM size; pass nil for a fresh cartridge.
func NewCartridge(rom []byte, savedRAM []byte) (*Cartridge, error) {
	header, err := ParseROMHeader(rom)
	if err != nil {
		return nil, err
	}

	fmt.Println(header)

	ram := make([]byte, header.RAMSize.Bytes())
	if savedRAM != nil {
		if len(savedRAM) != len(ram) {
			return nil, fmt.Errorf("save file size mismatch: got %d bytes, want %d", len(savedRAM), len(ram))
		}
		copy(ram, savedRAM)
	}

	return &Cartridge{
		ROM:        rom,
		RAM:        ram,
		Type:       header.CartridgeType,
		hasBattery: batteryBackedTypes()[header.CartridgeType],
		MBC3: MBC3{
			ROMBank: 1,
		},
	}, nil
}

func (c *Cartridge) String() string {
	return fmt.Sprintf(
		"Cartridge:\n"+
			"  Type:        %s\n"+
			"  Battery:     %t\n"+
			"  ROM:         %d bytes\n"+
			"  RAM:         %d bytes\n"+
			"  ROM Bank:    %d\n"+
			"  RAM Bank:    %d\n"+
			"  RAM Enabled: %t\n"+
			"  RTC Select:  %t",
		c.Type, c.hasBattery, len(c.ROM), len(c.RAM),
		c.MBC3.ROMBank, c.MBC3.RAMBank, c.MBC3.RAMEnabled, c.MBC3.RTCSelected,
	)
}

// SaveRAM persists battery-backed RAM to a save file; no-op for cartridges
// without battery-backed RAM.
func (c *Cartridge) SaveRAM(path string) error {
	if !c.hasBattery || len(c.RAM) == 0 {
		return nil
	}

	return os.WriteFile(path, c.RAM, 0644)
}

func (c *Cartridge) Read(addr uint16) byte {
	switch {
	case addr < 0x4000: // RomBank0
		return c.ROM[addr]
	case addr < 0x8000:
		base := int(c.MBC3.ROMBank) * 0x4000
		offset := int(addr - 0x4000)
		return c.ROM[base+offset]
	case addr < 0xA000:
		return 0xFF
	case addr < 0xC000:
		if !c.MBC3.RAMEnabled {
			return 0xFF
		}
		if c.MBC3.RTCSelected {
			// TODO: return the latched RTC register value; not implemented
			return 0xFF
		}
		base := int(c.MBC3.RAMBank) * 0x2000
		offset := int(addr) - 0xA000
		return c.RAM[base+offset]
	}

	return 0xFF
}

// The rom cannot actually be written, instead the MBC interpret these as commands to switch the banks
func (c *Cartridge) Write(addr uint16, value byte) {
	// MBC Controll registers
	if addr < 0x2000 { // enable/disable cartridge ram
		c.MBC3.RAMEnabled = (value & 0x0F) == 0xA
	} else if addr < 0x4000 { // select rom banks
		bank := value & 0x7f
		if bank == 0 {
			bank = 1
		}
		c.MBC3.ROMBank = bank
	} else if addr <= 0x5FFF { // select ram bank or rtc register
		switch {
		case value <= 0x03:
			c.MBC3.RTCSelected = false
			c.MBC3.RAMBank = value
		case value >= 0x08 && value <= 0x0C:
			c.MBC3.RTCSelected = true
			c.MBC3.RTCRegister = value
			// TODO: latch/read/write the actual RTC register; not implemented,
			// Pokemon Red doesn't use RTC
		}
	} else if addr <= 0x7FFF { // latch rtc registers
		// Pokemon dont require rtc
	}

	// RAM writes
	if addr < 0xA000 || addr >= 0xC000 || !c.MBC3.RAMEnabled {
		return
	}

	if c.MBC3.RTCSelected {
		// TODO: write the actual RTC register; not implemented
		return
	}

	base := int(c.MBC3.RAMBank) * 0x2000
	offset := int(addr) - 0xA000
	c.RAM[base+offset] = value
}
