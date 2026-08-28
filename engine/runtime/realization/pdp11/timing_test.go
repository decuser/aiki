package pdp11

import "testing"

func TestNominalTimingMatchesEstablishedMemoryWitnesses(t *testing.T) {
	cases := []struct {
		ir   uint16
		ns   uint32
		name string
	}{
		{0010110, 2420, "MOV R1,(R0)"},
		{0005210, 2550, "INC (R0)"},
		{0011002, 2240, "MOV (R0),R2"},
		{0012700, 2300, "MOV immediate,R0"},
	}
	for _, tc := range cases {
		got := nominalInstructionTiming(tc.ir, false, 0, false)
		if !got.known || got.ns != tc.ns {
			t.Fatalf("%s timing=%+v want %d ns", tc.name, got, tc.ns)
		}
	}
}

func TestNominalTimingManagedAddsPerCycleCost(t *testing.T) {
	got := nominalInstructionTiming(0010110, false, 0, false)
	if !got.known || got.ns != 2420 || got.cycles != 2 {
		t.Fatalf("MOV R1,(R0) timing=%+v", got)
	}
	if got.ns+uint32(got.cycles)*150 != 2720 {
		t.Fatalf("managed timing=%d", got.ns+uint32(got.cycles)*150)
	}
}

func TestNominalTimingEISUsesSourceShiftCount(t *testing.T) {
	ir := uint16(0072000) // ASH R0,R0 source mode 0, count in source value.
	got := nominalInstructionTiming(ir, false, 3, true)
	if !got.known || got.ns != 4300 || got.cycles != 1 {
		t.Fatalf("ASH timing=%+v", got)
	}
}
