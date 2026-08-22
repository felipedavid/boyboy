package main

import (
	"fmt"
	"strings"
)

type LicenseeCode string

const (
	LicenseeNone                LicenseeCode = "00"
	LicenseeNintendoRD1         LicenseeCode = "01"
	LicenseeCapcom              LicenseeCode = "08"
	LicenseeEA                  LicenseeCode = "13"
	LicenseeHudsonSoft18        LicenseeCode = "18"
	LicenseeBAI                 LicenseeCode = "19"
	LicenseeKSS                 LicenseeCode = "20"
	LicenseePlanningOfficeWADA  LicenseeCode = "22"
	LicenseePCMComplete         LicenseeCode = "24"
	LicenseeSanX                LicenseeCode = "25"
	LicenseeKemco               LicenseeCode = "28"
	LicenseeSETA                LicenseeCode = "29"
	LicenseeViacom              LicenseeCode = "30"
	LicenseeNintendo            LicenseeCode = "31"
	LicenseeBandai              LicenseeCode = "32"
	LicenseeOceanAcclaim33      LicenseeCode = "33"
	LicenseeKonami34            LicenseeCode = "34"
	LicenseeHectorSoft          LicenseeCode = "35"
	LicenseeTaito               LicenseeCode = "37"
	LicenseeHudsonSoft38        LicenseeCode = "38"
	LicenseeBanpresto           LicenseeCode = "39"
	LicenseeUbiSoft             LicenseeCode = "41"
	LicenseeAtlus               LicenseeCode = "42"
	LicenseeMalibu              LicenseeCode = "44"
	LicenseeAngel               LicenseeCode = "46"
	LicenseeBulletProofSoftware LicenseeCode = "47"
	LicenseeIrem                LicenseeCode = "49"
	LicenseeAbsolute            LicenseeCode = "50"
	LicenseeAcclaim             LicenseeCode = "51"
	LicenseeActivision          LicenseeCode = "52"
	LicenseeSammy               LicenseeCode = "53"
	LicenseeKonami54            LicenseeCode = "54"
	LicenseeHiTechExpressions   LicenseeCode = "55"
	LicenseeLJN                 LicenseeCode = "56"
	LicenseeMatchbox            LicenseeCode = "57"
	LicenseeMattel              LicenseeCode = "58"
	LicenseeMiltonBradley       LicenseeCode = "59"
	LicenseeTitus               LicenseeCode = "60"
	LicenseeVirginGames         LicenseeCode = "61"
	LicenseeLucasfilmGames      LicenseeCode = "64"
	LicenseeOceanSoftware       LicenseeCode = "67"
	LicenseeEA69                LicenseeCode = "69"
	LicenseeInfogrames          LicenseeCode = "70"
	LicenseeInterplay           LicenseeCode = "71"
	LicenseeBroderbund          LicenseeCode = "72"
	LicenseeSculpturedSoftware  LicenseeCode = "73"
	LicenseeSalesCurve          LicenseeCode = "75"
	LicenseeTHQ                 LicenseeCode = "78"
	LicenseeAccolade            LicenseeCode = "79"
	LicenseeMisawa              LicenseeCode = "80"
	LicenseeLOZCG               LicenseeCode = "83"
	LicenseeTokumaShoten        LicenseeCode = "86"
	LicenseeTsukudaOriginal     LicenseeCode = "87"
	LicenseeChunsoft            LicenseeCode = "91"
	LicenseeVideoSystem         LicenseeCode = "92"
	LicenseeOceanAcclaim93      LicenseeCode = "93"
	LicenseeVarie               LicenseeCode = "95"
	LicenseeYonezawaSPal        LicenseeCode = "96"
	LicenseeKaneko              LicenseeCode = "97"
	LicenseePackInVideo         LicenseeCode = "99"
	LicenseeBottomUp            LicenseeCode = "9H"
	LicenseeKonamiYuGiOh        LicenseeCode = "A4"
	LicenseeMTO                 LicenseeCode = "BL"
	LicenseeKodansha            LicenseeCode = "DK"
)

var licenseeNames = map[LicenseeCode]string{
	LicenseeNone:                "None",
	LicenseeNintendoRD1:         "Nintendo Research & Development 1",
	LicenseeCapcom:              "Capcom",
	LicenseeEA:                  "EA (Electronic Arts)",
	LicenseeHudsonSoft18:        "Hudson Soft",
	LicenseeBAI:                 "B-AI",
	LicenseeKSS:                 "KSS",
	LicenseePlanningOfficeWADA:  "Planning Office WADA",
	LicenseePCMComplete:         "PCM Complete",
	LicenseeSanX:                "San-X",
	LicenseeKemco:               "Kemco",
	LicenseeSETA:                "SETA Corporation",
	LicenseeViacom:              "Viacom",
	LicenseeNintendo:            "Nintendo",
	LicenseeBandai:              "Bandai",
	LicenseeOceanAcclaim33:      "Ocean Software/Acclaim Entertainment",
	LicenseeKonami34:            "Konami",
	LicenseeHectorSoft:          "HectorSoft",
	LicenseeTaito:               "Taito",
	LicenseeHudsonSoft38:        "Hudson Soft",
	LicenseeBanpresto:           "Banpresto",
	LicenseeUbiSoft:             "Ubi Soft",
	LicenseeAtlus:               "Atlus",
	LicenseeMalibu:              "Malibu Interactive",
	LicenseeAngel:               "Angel",
	LicenseeBulletProofSoftware: "Bullet-Proof Software",
	LicenseeIrem:                "Irem",
	LicenseeAbsolute:            "Absolute",
	LicenseeAcclaim:             "Acclaim Entertainment",
	LicenseeActivision:          "Activision",
	LicenseeSammy:               "Sammy USA Corporation",
	LicenseeKonami54:            "Konami",
	LicenseeHiTechExpressions:   "Hi Tech Expressions",
	LicenseeLJN:                 "LJN",
	LicenseeMatchbox:            "Matchbox",
	LicenseeMattel:              "Mattel",
	LicenseeMiltonBradley:       "Milton Bradley Company",
	LicenseeTitus:               "Titus Interactive",
	LicenseeVirginGames:         "Virgin Games Ltd.",
	LicenseeLucasfilmGames:      "Lucasfilm Games",
	LicenseeOceanSoftware:       "Ocean Software",
	LicenseeEA69:                "EA (Electronic Arts)",
	LicenseeInfogrames:          "Infogrames",
	LicenseeInterplay:           "Interplay Entertainment",
	LicenseeBroderbund:          "Broderbund",
	LicenseeSculpturedSoftware:  "Sculptured Software",
	LicenseeSalesCurve:          "The Sales Curve Limited",
	LicenseeTHQ:                 "THQ",
	LicenseeAccolade:            "Accolade",
	LicenseeMisawa:              "Misawa Entertainment",
	LicenseeLOZCG:               "LOZC G.",
	LicenseeTokumaShoten:        "Tokuma Shoten",
	LicenseeTsukudaOriginal:     "Tsukuda Original",
	LicenseeChunsoft:            "Chunsoft Co.",
	LicenseeVideoSystem:         "Video System",
	LicenseeOceanAcclaim93:      "Ocean Software/Acclaim Entertainment",
	LicenseeVarie:               "Varie",
	LicenseeYonezawaSPal:        "Yonezawa/S’Pal",
	LicenseeKaneko:              "Kaneko",
	LicenseePackInVideo:         "Pack-In-Video",
	LicenseeBottomUp:            "Bottom Up",
	LicenseeKonamiYuGiOh:        "Konami (Yu-Gi-Oh!)",
	LicenseeMTO:                 "MTO",
	LicenseeKodansha:            "Kodansha",
}

func (c LicenseeCode) String() string {
	if name, ok := licenseeNames[c]; ok {
		return name
	}
	return "Unknown"
}

func ParseLicenseeCode(s string) LicenseeCode {
	return LicenseeCode(s)
}

type CartridgeType byte

const (
	CartROMOnly                    CartridgeType = 0x00
	CartMBC1                       CartridgeType = 0x01
	CartMBC1RAM                    CartridgeType = 0x02
	CartMBC1RAMBattery             CartridgeType = 0x03
	CartMBC2                       CartridgeType = 0x05
	CartMBC2Battery                CartridgeType = 0x06
	CartROMRAM                     CartridgeType = 0x08
	CartROMRAMBattery              CartridgeType = 0x09
	CartMMM01                      CartridgeType = 0x0B
	CartMMM01RAM                   CartridgeType = 0x0C
	CartMMM01RAMBattery            CartridgeType = 0x0D
	CartMBC3TimerBattery           CartridgeType = 0x0F
	CartMBC3TimerRAMBattery        CartridgeType = 0x10
	CartMBC3                       CartridgeType = 0x11
	CartMBC3RAM                    CartridgeType = 0x12
	CartMBC3RAMBattery             CartridgeType = 0x13
	CartMBC5                       CartridgeType = 0x19
	CartMBC5RAM                    CartridgeType = 0x1A
	CartMBC5RAMBattery             CartridgeType = 0x1B
	CartMBC5Rumble                 CartridgeType = 0x1C
	CartMBC5RumbleRAM              CartridgeType = 0x1D
	CartMBC5RumbleRAMBattery       CartridgeType = 0x1E
	CartMBC6                       CartridgeType = 0x20
	CartMBC7SensorRumbleRAMBattery CartridgeType = 0x22
	CartPocketCamera               CartridgeType = 0xFC
	CartBandaiTAMA5                CartridgeType = 0xFD
	CartHuC3                       CartridgeType = 0xFE
	CartHuC1RAMBattery             CartridgeType = 0xFF
)

var cartridgeTypeNames = map[CartridgeType]string{
	CartROMOnly:                    "ROM ONLY",
	CartMBC1:                       "MBC1",
	CartMBC1RAM:                    "MBC1+RAM",
	CartMBC1RAMBattery:             "MBC1+RAM+BATTERY",
	CartMBC2:                       "MBC2",
	CartMBC2Battery:                "MBC2+BATTERY",
	CartROMRAM:                     "ROM+RAM",
	CartROMRAMBattery:              "ROM+RAM+BATTERY",
	CartMMM01:                      "MMM01",
	CartMMM01RAM:                   "MMM01+RAM",
	CartMMM01RAMBattery:            "MMM01+RAM+BATTERY",
	CartMBC3TimerBattery:           "MBC3+TIMER+BATTERY",
	CartMBC3TimerRAMBattery:        "MBC3+TIMER+RAM+BATTERY",
	CartMBC3:                       "MBC3",
	CartMBC3RAM:                    "MBC3+RAM",
	CartMBC3RAMBattery:             "MBC3+RAM+BATTERY",
	CartMBC5:                       "MBC5",
	CartMBC5RAM:                    "MBC5+RAM",
	CartMBC5RAMBattery:             "MBC5+RAM+BATTERY",
	CartMBC5Rumble:                 "MBC5+RUMBLE",
	CartMBC5RumbleRAM:              "MBC5+RUMBLE+RAM",
	CartMBC5RumbleRAMBattery:       "MBC5+RUMBLE+RAM+BATTERY",
	CartMBC6:                       "MBC6",
	CartMBC7SensorRumbleRAMBattery: "MBC7+SENSOR+RUMBLE+RAM+BATTERY",
	CartPocketCamera:               "POCKET CAMERA",
	CartBandaiTAMA5:                "BANDAI TAMA5",
	CartHuC3:                       "HuC3",
	CartHuC1RAMBattery:             "HuC1+RAM+BATTERY",
}

func (c CartridgeType) String() string {
	if s, ok := cartridgeTypeNames[c]; ok {
		return s
	}
	return "UNKNOWN"
}

type ROMSizeCode byte
type RAMSizeCode byte

const (
	ROMSize32KiB  ROMSizeCode = 0x00
	ROMSize64KiB  ROMSizeCode = 0x01
	ROMSize128KiB ROMSizeCode = 0x02
	ROMSize256KiB ROMSizeCode = 0x03
	ROMSize512KiB ROMSizeCode = 0x04
	ROMSize1MiB   ROMSizeCode = 0x05
	ROMSize2MiB   ROMSizeCode = 0x06
	ROMSize4MiB   ROMSizeCode = 0x07
	ROMSize8MiB   ROMSizeCode = 0x08
	ROMSize1_1MiB ROMSizeCode = 0x52
	ROMSize1_2MiB ROMSizeCode = 0x53
	ROMSize1_5MiB ROMSizeCode = 0x54

	RAMSizeNone   RAMSizeCode = 0x00
	RAMSizeUnused RAMSizeCode = 0x01
	RAMSize8KiB   RAMSizeCode = 0x02
	RAMSize32KiB  RAMSizeCode = 0x03
	RAMSize128KiB RAMSizeCode = 0x04
	RAMSize64KiB  RAMSizeCode = 0x05
)

var romSizeNames = map[ROMSizeCode]string{
	ROMSize32KiB:  "32 KiB",
	ROMSize64KiB:  "64 KiB",
	ROMSize128KiB: "128 KiB",
	ROMSize256KiB: "256 KiB",
	ROMSize512KiB: "512 KiB",
	ROMSize1MiB:   "1 MiB",
	ROMSize2MiB:   "2 MiB",
	ROMSize4MiB:   "4 MiB",
	ROMSize8MiB:   "8 MiB",
	ROMSize1_1MiB: "1.1 MiB",
	ROMSize1_2MiB: "1.2 MiB",
	ROMSize1_5MiB: "1.5 MiB",
}

var ramSizeNames = map[RAMSizeCode]string{
	RAMSizeNone:   "No RAM",
	RAMSizeUnused: "Unused",
	RAMSize8KiB:   "8 KiB",
	RAMSize32KiB:  "32 KiB",
	RAMSize128KiB: "128 KiB",
	RAMSize64KiB:  "64 KiB",
}

func (r ROMSizeCode) String() string {
	if s, ok := romSizeNames[r]; ok {
		return s
	}
	return "UNKNOWN"
}

func (r ROMSizeCode) Bytes() int {
	switch r {
	case ROMSize32KiB:
		return 32 * 1024
	case ROMSize64KiB:
		return 64 * 1024
	case ROMSize128KiB:
		return 128 * 1024
	case ROMSize256KiB:
		return 256 * 1024
	case ROMSize512KiB:
		return 512 * 1024
	case ROMSize1MiB:
		return 1 * 1024 * 1024
	case ROMSize2MiB:
		return 2 * 1024 * 1024
	case ROMSize4MiB:
		return 4 * 1024 * 1024
	case ROMSize8MiB:
		return 8 * 1024 * 1024
	case ROMSize1_1MiB:
		return 72 * 16 * 1024
	case ROMSize1_2MiB:
		return 80 * 16 * 1024
	case ROMSize1_5MiB:
		return 96 * 16 * 1024
	default:
		return 0
	}
}

func (r ROMSizeCode) Banks() int {
	switch r {
	case ROMSize32KiB:
		return 2
	case ROMSize64KiB:
		return 4
	case ROMSize128KiB:
		return 8
	case ROMSize256KiB:
		return 16
	case ROMSize512KiB:
		return 32
	case ROMSize1MiB:
		return 64
	case ROMSize2MiB:
		return 128
	case ROMSize4MiB:
		return 256
	case ROMSize8MiB:
		return 512
	case ROMSize1_1MiB:
		return 72
	case ROMSize1_2MiB:
		return 80
	case ROMSize1_5MiB:
		return 96
	default:
		return 0
	}
}

func (r RAMSizeCode) String() string {
	if s, ok := ramSizeNames[r]; ok {
		return s
	}
	return "UNKNOWN"
}

func (r RAMSizeCode) Bytes() int {
	switch r {
	case RAMSizeNone, RAMSizeUnused:
		return 0
	case RAMSize8KiB:
		return 8 * 1024
	case RAMSize32KiB:
		return 32 * 1024
	case RAMSize128KiB:
		return 128 * 1024
	case RAMSize64KiB:
		return 64 * 1024
	default:
		return 0
	}
}

func (r RAMSizeCode) Banks() int {
	switch r {
	case RAMSizeNone, RAMSizeUnused:
		return 0
	case RAMSize8KiB:
		return 1
	case RAMSize32KiB:
		return 4
	case RAMSize128KiB:
		return 16
	case RAMSize64KiB:
		return 8
	default:
		return 0
	}
}

type DestinationCode byte

const (
	DestinationCodeJapan     DestinationCode = 0x00
	DestionationCodeOverseas DestinationCode = 0x01
)

var destinationCodeStr = map[DestinationCode]string{
	DestinationCodeJapan:     "Japan (and possibly overseas)",
	DestionationCodeOverseas: "Overseas only",
}

func (d DestinationCode) String() string {
	if s, ok := destinationCodeStr[d]; ok {
		return s
	}
	return "UNKNOWN"
}

type ROMHeader struct {
	EntryPoint       [4]byte         // 0x0100-0x0103
	NintendoLogo     [48]byte        // 0x0104-0x0133
	Title            [16]byte        // 0x0134-0x0143
	ManufacturerCode [4]byte         // 0x013F-0x0142
	CGB              byte            // 0x0143
	Licensee         [2]byte         // 0x0144-0x0145 (new licensee code)
	SGBFlag          byte            // 0x0146
	CartridgeType    CartridgeType   // 0x0147
	ROMSize          ROMSizeCode     // 0x0148
	RAMSize          RAMSizeCode     // 0x0149
	Destination      DestinationCode // 0x014A
	OldLicenseeCode  byte            // 0x014B
	MaskROMVersion   byte            // 0
	HeaderChecksum   byte            // 0x014D
	GlobalChecksum   [2]byte         // 0x014E-0x014F
}

func (h ROMHeader) String() string {
	title := strings.TrimRight(string(h.Title[:]), "\x00")
	manufacturer := strings.TrimRight(string(h.ManufacturerCode[:]), "\x00")
	licensee := ParseLicenseeCode(string(h.Licensee[:]))

	cgb := "No"
	switch h.CGB {
	case 0x80:
		cgb = "CGB compatible"
	case 0xC0:
		cgb = "CGB only"
	}

	sgb := "No"
	if h.SGBFlag == 0x03 {
		sgb = "Yes"
	}

	return fmt.Sprintf(
		"ROM Header:\n"+
			"  Title:            %q\n"+
			"  Manufacturer:     %q\n"+
			"  CGB Flag:         %s (0x%02X)\n"+
			"  SGB Flag:         %s (0x%02X)\n"+
			"  Licensee:         %s (%q, old=0x%02X)\n"+
			"  Cartridge Type:   %s (0x%02X)\n"+
			"  ROM Size:         %s (%d banks)\n"+
			"  RAM Size:         %s (%d banks)\n"+
			"  Destination:      %s\n"+
			"  Mask ROM Version: 0x%02X\n"+
			"  Header Checksum:  0x%02X\n"+
			"  Global Checksum:  0x%02X%02X",
		title,
		manufacturer,
		cgb, h.CGB,
		sgb, h.SGBFlag,
		licensee, string(h.Licensee[:]), h.OldLicenseeCode,
		h.CartridgeType, byte(h.CartridgeType),
		h.ROMSize, h.ROMSize.Banks(),
		h.RAMSize, h.RAMSize.Banks(),
		h.Destination,
		h.MaskROMVersion,
		h.HeaderChecksum,
		h.GlobalChecksum[0], h.GlobalChecksum[1],
	)
}

func ParseROMHeader(rom []byte) (ROMHeader, error) {
	var h ROMHeader

	if len(rom) < 0x150 {
		return h, fmt.Errorf("rom too small: got %d bytes, need at least 0x150", len(rom))
	}

	copy(h.EntryPoint[:], rom[0x100:0x104])
	copy(h.NintendoLogo[:], rom[0x104:0x134])
	copy(h.Title[:], rom[0x134:0x144])
	copy(h.ManufacturerCode[:], rom[0x13F:0x143])

	h.CGB = rom[0x143]
	copy(h.Licensee[:], rom[0x144:0x146])
	h.SGBFlag = rom[0x146]
	h.CartridgeType = CartridgeType(rom[0x147])
	h.ROMSize = ROMSizeCode(rom[0x148])
	h.RAMSize = RAMSizeCode(rom[0x149])
	h.Destination = DestinationCode(rom[0x14A])
	h.OldLicenseeCode = rom[0x14B]
	h.MaskROMVersion = rom[0x14C]
	h.HeaderChecksum = rom[0x14D]
	copy(h.GlobalChecksum[:], rom[0x14E:0x150])

	return h, nil
}
