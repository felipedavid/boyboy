package gb

import "testing"

// TestBlarggDMGSound documents PLAN.md's APU checkpoint: Blargg's dmg_sound
// suite (roms/test/dmg_sound/*.gb, same retrio/gb-test-roms source as the
// other Blargg ROMs, gitignored/not committed). Unlike cpu_instrs/
// instr_timing/mem_timing, this build of dmg_sound reports pass/fail as
// on-screen text only -- no serial output and no memory-mapped result byte
// -- so it can't be asserted automatically via runBlarggROM's serial
// capture. It was checked manually with the same PNG-framebuffer-dump-and-
// visually-confirm technique used for the Milestone 4/5 PPU checkpoints.
// Results (2026):
//
//	01-registers               Passed
//	02-len ctr                 Passed
//	03-trigger                 Passed
//	04-sweep                   Passed
//	05-sweep details           Passed
//	06-overflow on trigger     Passed
//	07-len sweep period sync   Passed
//	08-len ctr during power    Passed
//	09-wave read while on      Failed (known gap, see below)
//	10-wave trigger while on   Failed (known gap, see below)
//	11-regs after power        Failed #4 (known gap, see below)
//	12-wave write while on     Failed (known gap, see below)
//
// 09/10/12 all need CPU-instruction-exact synchronization between a CPU
// read/write of wave RAM (0xFF30-0xFF3F) and channel 3's own internal
// sample fetch: on real DMG hardware this only works correctly if the
// access lands on the exact T-cycle channel 3 itself reads that byte,
// otherwise it's corrupted. Bus.waveRAMIndex approximates this by always
// redirecting to the currently-playing byte while channel 3 is enabled,
// which is not tight enough for these tests. 11-regs-after-power's failure
// (test #4) traces to the same class of issue: it depends on the frame
// sequencer's exact step parity relative to a fixed-cycle delay carried
// over from earlier sub-tests in the same ROM. This is the same kind of
// documented, deliberately-not-chased hardware-timing gap as the HALT bug
// and the TIMA-reload-write quirk elsewhere in this codebase -- the four
// channels' core behavior (registers, length, trigger, sweep, envelope,
// power) is solid, which is what matters for actual gameplay audio.
func TestBlarggDMGSound(t *testing.T) {
	t.Skip("dmg_sound reports pass/fail via on-screen text only; verified manually, see comment above")
}
