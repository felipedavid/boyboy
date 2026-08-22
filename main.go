package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/felipedavid/boyboy/internal/gb"
	rl "github.com/gen2brain/raylib-go/raylib"
)

// cyclesPerFrame is the real DMG clock's T-cycle count per 59.7fps frame
// (4194304 Hz / 59.7). The main loop runs the CPU until it's stepped at
// least this many cycles, then presents whatever the PPU has rendered.
const cyclesPerFrame = 70224

const windowScale = 4

// audioSampleRate must match internal/gb's apuSampleRate -- Bus.DrainAudio
// produces samples at that fixed rate.
const audioSampleRate = 44100

// audioStreamBufferFrames is the fixed chunk size (in stereo frames) fed to
// raylib's audio stream each push. Bus.DrainAudio's per-frame sample count
// varies slightly (the resampler doesn't divide the video frame evenly), so
// drained samples are queued and only pushed in these fixed-size chunks --
// pushing arbitrarily-sized chunks against a fixed-size ring buffer is what
// produces raylib's "Buffer not available for updating" warning/glitches.
const audioStreamBufferFrames = 2048

// keymap maps host keyboard keys to Game Boy buttons.
var keymap = map[int32]gb.Button{
	rl.KeyRight:     gb.ButtonRight,
	rl.KeyLeft:      gb.ButtonLeft,
	rl.KeyUp:        gb.ButtonUp,
	rl.KeyDown:      gb.ButtonDown,
	rl.KeyZ:         gb.ButtonA,
	rl.KeyX:         gb.ButtonB,
	rl.KeyBackspace: gb.ButtonSelect,
	rl.KeyEnter:     gb.ButtonStart,
}

// shadeColor maps the framebuffer's post-palette shade index (0=lightest)
// to the classic DMG green palette.
var shadeColor = [4]color3{
	{0xE0, 0xF8, 0xD0},
	{0x88, 0xC0, 0x70},
	{0x34, 0x68, 0x56},
	{0x08, 0x18, 0x20},
}

type color3 [3]byte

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

	gameboy := gb.NewGameBoy(cartridge)
	gameboy.SkipBootROM()

	rl.InitWindow(gb.ScreenW*windowScale, gb.ScreenH*windowScale, "boyboy")
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)

	blank := rl.GenImageColor(gb.ScreenW, gb.ScreenH, rl.Black)
	tex := rl.LoadTextureFromImage(blank)
	rl.UnloadImage(blank)
	defer rl.UnloadTexture(tex)

	pixels := make([]byte, gb.ScreenW*gb.ScreenH*4)
	dest := rl.Rectangle{Width: float32(gb.ScreenW * windowScale), Height: float32(gb.ScreenH * windowScale)}
	src := rl.Rectangle{Width: float32(gb.ScreenW), Height: float32(gb.ScreenH)}

	rl.SetAudioStreamBufferSizeDefault(audioStreamBufferFrames * 2)
	rl.InitAudioDevice()
	defer rl.CloseAudioDevice()

	audioStream := rl.LoadAudioStream(audioSampleRate, 32, 2) // 32-bit float, stereo
	defer rl.UnloadAudioStream(audioStream)
	rl.PlayAudioStream(audioStream)

	var audioQueue []float32
	const audioChunkLen = audioStreamBufferFrames * 2 // stereo-interleaved

	for !rl.WindowShouldClose() {
		for key, btn := range keymap {
			gameboy.Bus.SetButton(btn, rl.IsKeyDown(key))
		}

		for cycles := 0; cycles < cyclesPerFrame; {
			cycles += gameboy.CPU.Step()
		}

		fillPixels(pixels, &gameboy.Bus.Framebuffer)
		rl.UpdateTexture(tex, pixels)

		audioQueue = append(audioQueue, gameboy.Bus.DrainAudio()...)
		for len(audioQueue) >= audioChunkLen && rl.IsAudioStreamProcessed(audioStream) {
			rl.UpdateAudioStream(audioStream, audioQueue[:audioChunkLen])
			audioQueue = audioQueue[audioChunkLen:]
		}

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		rl.DrawTexturePro(tex, src, dest, rl.Vector2{}, 0, rl.White)
		rl.EndDrawing()
	}
}

// fillPixels expands the framebuffer's one-byte-per-pixel shade indices
// into an RGBA8 buffer raylib's UpdateTexture can stream to the GPU.
func fillPixels(dst []byte, fb *[gb.ScreenW * gb.ScreenH]byte) {
	for i, shade := range fb {
		c := shadeColor[shade]
		dst[i*4+0] = c[0]
		dst[i*4+1] = c[1]
		dst[i*4+2] = c[2]
		dst[i*4+3] = 0xFF
	}
}
