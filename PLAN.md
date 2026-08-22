# Plan: get Pokemon Red running

Goal: fastest realistic path from where the code is today to a playable
Pokemon Red. Each milestone produces something you can actually run/test
before moving to the next — don't skip the checkpoints, they're what catch
bugs before they compound into "why is the game just frozen" three
milestones later.

## Where we are

- `cartridge.go` / `rom.go`: header parsing, MBC3 ROM/RAM banking
  (read+write), battery save load/save. Done.
- `gameboy.go`: empty `GameBoy{ Cart Cartridge }` struct. Nothing else
  exists yet — no CPU, no memory bus, no PPU, no timers, no interrupts,
  no input, no display.

Pokemon Red specifics that matter for this plan: DMG game (not CGB-only),
MBC3+RAM+BATTERY (no RTC in this cart), uses SGB flag but doesn't require
SGB support to run. So: no RTC needed, no CGB PPU features needed, no SGB
command handling needed. That simplifies things a lot.

## Milestone 1 — Memory bus (MMU)

Everything downstream needs one place that turns a 16-bit address into a
byte. Build `Memory`/`Bus` covering the full map:

- `0x0000-0x7FFF` → `Cartridge.Read`/`Write` (ROM, banked)
- `0x8000-0x9FFF` → VRAM (8KB, plain byte slice for now)
- `0xA000-0xBFFF` → `Cartridge.Read`/`Write` (cart RAM)
- `0xC000-0xDFFF` → WRAM (8KB)
- `0xE000-0xFDFF` → echo of WRAM (mirror, required — some games rely on it)
- `0xFE00-0xFE9F` → OAM (sprite attribute table)
- `0xFEA0-0xFEFF` → unusable, reads return 0xFF
- `0xFF00-0xFF7F` → I/O registers (joypad, timer, sound, LCD — stub as a
  flat byte array first, wire real behavior in later milestones)
- `0xFF80-0xFFFE` → HRAM (127 bytes)
- `0xFFFF` → IE register

**Checkpoint:** unit test that writes/reads a value at one address in each
region and confirms it round-trips, and that `0xE000` mirrors `0xC000`.

## Milestone 2 — CPU core (SM83)

This is the bulk of the work and the thing most likely to eat time if
rushed. Build:

- Registers: `A F B C D E H L SP PC`, plus the paired 16-bit views
  (`AF BC DE HL`).
- Flag helpers for `Z N H C` in `F`.
- Fetch-decode-execute loop driven off the bus from Milestone 1.
- All unprefixed opcodes (~245) and all `0xCB`-prefixed opcodes (~256).
  Don't hand-roll all ~500 from scratch — generate the dispatch table from
  a data-driven opcode list (there are well-known JSON opcode tables for
  SM83) so you're writing one general executor per instruction *class*
  (LD, ADD, JP, CALL, RET, bit ops, ...) rather than 500 one-off functions.
- Cycle counts per instruction (needed later for PPU/timer sync — get
  these right now while you're already looking at each opcode).
- Interrupt dispatch mechanism (checks `IE & IF`, pushes PC, jumps to
  vector) — the *mechanism* only; actual interrupt sources come in
  Milestone 3.

**Checkpoint (important, don't skip):** run Blargg's `cpu_instrs` test
ROM. It writes pass/fail text over the serial port — you don't need real
serial hardware, just capture bytes written to the serial I/O register and
print them. If this test ROM doesn't print "Passed" for all 11 sub-tests,
Pokemon Red will not run correctly and you'll be debugging blind later.
This is the single highest-leverage checkpoint in the whole plan.

## Milestone 3 — Interrupts + Timer

- Implement `DIV` (increments at 16384Hz, resets on write), `TIMA`,
  `TMA`, `TAC` (configurable frequency), and the timer interrupt on
  `TIMA` overflow.
- Wire the 5 interrupt sources into `IE`/`IF`: VBlank, LCD STAT, Timer,
  Serial, Joypad. VBlank and STAT sources won't fire for real until
  Milestone 4, but the register plumbing (`IF` bits set, cleared on
  service) should be correct now.

**Checkpoint:** Blargg's `instr_timing` and `mem_timing` test ROMs.

## Milestone 4 — PPU (the LCD controller)

Scanline-based renderer (don't try to do full pixel-FIFO accuracy yet —
scanline-at-a-time background/window/sprite rendering is enough to run
Pokemon Red correctly):

- `LCDC`, `STAT`, `SCY`, `SCX`, `LY`, `LYC`, `WY`, `WX`, `BGP`, `OBP0`,
  `OBP1` registers.
- Mode state machine per scanline: OAM search (mode 2) → pixel transfer
  (mode 3) → HBlank (mode 0) → VBlank (mode 1) for lines 144-153, with
  correct cycle counts per mode (this is what STAT interrupts key off).
- Background rendering from the tile map + tile data (respecting the
  `LCDC` tile data/tile map select bits).
- Window rendering (Pokemon Red uses the window for menus/text boxes —
  you'll notice immediately if this is missing or wrong).
- Sprite rendering (OAM, 8x8/8x16 mode, priority, palette, X/Y flip).
- Produce a 160x144 framebuffer, one frame per VBlank.

**Checkpoint:** point the framebuffer at a raw PPM/PNG dump for a few
frames and visually confirm the Nintendo logo scrolls in during boot and
the title screen renders. This is the first moment it'll *look* like a
Game Boy.

## Milestone 5 — Boot sequence

You can skip emulating the physical boot ROM: instead, initialize CPU
registers and I/O registers directly to their documented post-boot
values (well-documented for DMG) and jump straight to `PC = 0x0100`. This
skips the Nintendo logo scroll/chime but gets you into the game in one
step, which matters for "ASAP." (Real boot ROM emulation is a nice-to-have
you can add later if you want the intro animation.)

## Milestone 6 — Display + Input frontend

- Use [raylib-go](https://github.com/gen2brain/raylib-go) (already pulled
  in for the debugger UI) to blit the 160x144 framebuffer as a streamed
  GPU texture and read keyboard state — one dependency covers both the
  game window and the ImGui-based debugger (via `cimgui-go`'s raylib
  backend), instead of adding a second windowing/audio stack.
- Joypad register (`0xFF00`): map keyboard keys to Up/Down/Left/Right/A/B/
  Start/Select, wire button presses to the joypad interrupt.
- Main loop: step the CPU, keep PPU/timer in lockstep by cycles consumed
  per instruction, present the framebuffer once per VBlank, poll input,
  target ~59.7 FPS (throttle or vsync via the graphics library).

**Checkpoint:** boot Pokemon Red, see the title screen, move the
character with the keyboard.

## Milestone 7 — Play-test and fix what breaks

Pokemon Red will surface bugs the test ROMs don't catch: menu
transitions, battle screens, save/load (you already have `LoadRAM`/
`SaveRAM` wired — verify a save actually round-trips through a real play
session now). Expect a punch-list of small PPU/CPU edge cases here rather
than one big thing.

## Explicitly deferred (not needed to get Pokemon Red running)

- **APU/sound** — game is fully playable silent; add once it's running.
- **RTC (MBC3 real-time clock)** — Pokemon Red's cartridge type is
  MBC3+RAM+BATTERY, no RTC. Needed for Gold/Silver/Crystal, not Red.
- **SGB command handling** — Red sets the SGB flag but plays fine as a
  plain DMG game without SGB border/palette support.
- **CGB-only features** — Red is DMG-compatible; skip CGB PPU/palette
  modes entirely.
- **Boot ROM accuracy** — see Milestone 5, just seed post-boot state.
- **Cycle-accurate PPU (pixel FIFO)** — scanline rendering is enough for
  correctness on this game; only revisit if you see specific visual bugs
  scanline rendering can't reproduce (rare mid-scanline raster effects).

## Suggested order recap

1. Memory bus
2. CPU core → **validate against `cpu_instrs`**
3. Interrupts + timer → validate against `instr_timing`/`mem_timing`
4. PPU → visually confirm boot logo/title screen
5. Skip-boot register init
6. Display + input (ebiten) → **boot into the game, walk around**
7. Play-test fixes

Milestones 1-3 are foundational and must be correct before 4-6 will make
sense to debug. Don't parallelize CPU and PPU work — a wrong CPU makes PPU
bugs impossible to diagnose.
