package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/felipedavid/boyboy/internal/gb"
)

func main() {
	romFile := "./roms/pkm_red.gb"
	saveFile := strings.TrimSuffix(romFile, filepath.Ext(romFile)) + ".sav"

	rom, err := os.ReadFile(romFile)
	if err != nil {
		fmt.Println("Unable to read file")
		os.Exit(-1)
	}

	savedRAM, err := os.ReadFile(saveFile)
	if errors.Is(err, os.ErrNotExist) {
		savedRAM = nil
	} else if err != nil {
		fmt.Println("Unable to load save file:", err)
		os.Exit(-1)
	}

	cartridge, err := gb.NewCartridge(rom, savedRAM)
	if err != nil {
		fmt.Println("Unable to load cartridge:", err)
		os.Exit(-1)
	}

	defer func() {
		if err := cartridge.SaveRAM(saveFile); err != nil {
			fmt.Println("Unable to write save file:", err)
		}
	}()

	fmt.Println(cartridge)
}
