package gb

import "testing"

// TestBlarggInstrTiming and TestBlarggMemTiming are PLAN.md's Milestone 3
// checkpoint: they check that every instruction (and every memory access
// within an instruction) takes exactly the right number of cycles, which
// exercises the same serial-output-capture technique as the cpu_instrs
// checkpoint in cpu_instrs_test.go.
func TestBlarggInstrTiming(t *testing.T) {
	runBlarggROM(t, "../../roms/test/instr_timing.gb")
}

func TestBlarggMemTiming(t *testing.T) {
	tests := []struct {
		name string
		file string
	}{
		{name: "01-read_timing", file: "mem_timing_individual/01-read_timing.gb"},
		{name: "02-write_timing", file: "mem_timing_individual/02-write_timing.gb"},
		{name: "03-modify_timing", file: "mem_timing_individual/03-modify_timing.gb"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runBlarggROM(t, "../../roms/test/"+tt.file)
		})
	}
}

func TestBlarggMemTimingCombined(t *testing.T) {
	runBlarggROM(t, "../../roms/test/mem_timing.gb")
}
