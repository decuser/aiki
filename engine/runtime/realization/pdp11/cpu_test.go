package pdp11

import (
	"aiki/engine/semantics/value"
	"testing"
)

func newCPU(t testing.TB) (*CPU, *value.FixedStore, *value.FixedStore) {
	t.Helper()
	regs := &value.FixedStore{Kind: "word", Words: make([]uint16, cpuRegisterWords)}
	mem := &value.FixedStore{Kind: "word", Words: make([]uint16, 32768)}
	cpu, err := NewCPUCore(regs, mem)
	if err != nil {
		t.Fatal(err)
	}
	return cpu, regs, mem
}

func TestCPUSingleInstructionMechanics(t *testing.T) {
	cpu, regs, mem := newCPU(t)
	regs.Words[cpuPC] = 01000
	regs.Words[cpuPSW] = pswC | pswN | pswZ | pswV
	mem.Words[01000>>1] = 012701 // MOV #word,R1
	mem.Words[01002>>1] = 0100000

	got := cpu.Step()
	if got.Status != CPUComplete || got.PC != 01004 || got.IR != 012701 || got.ModeledNS != 2300 {
		t.Fatalf("MOV result = %+v", got)
	}
	if regs.Words[cpuR1] != 0100000 || regs.Words[cpuPSW] != pswC|pswN {
		t.Fatalf("MOV regs r1=%06o psw=%06o", regs.Words[cpuR1], regs.Words[cpuPSW])
	}
	bc := cpu.Bus().Counts()
	if bc.DATI != 2 || bc.DATIP != 0 || bc.DATO != 0 || bc.DATOB != 0 {
		t.Fatalf("MOV bus counts = %+v", bc)
	}
	cs := cpu.Core().State()
	if cs.Reads != 2 || cs.Writes != 0 || cs.LastAddr != 01002 || cs.LastData != 0100000 {
		t.Fatalf("MOV core state = %+v", cs)
	}

	mem.Words[01004>>1] = 005201 // INC R1
	got = cpu.Step()
	if got.Status != CPUComplete || got.PC != 01006 || got.ModeledNS != 990 {
		t.Fatalf("INC result = %+v", got)
	}
	if regs.Words[cpuR1] != 0100001 || regs.Words[cpuPSW] != pswC|pswN {
		t.Fatalf("INC regs r1=%06o psw=%06o", regs.Words[cpuR1], regs.Words[cpuPSW])
	}
}

func TestCPUWAITIsInsideRealization(t *testing.T) {
	cpu, regs, mem := newCPU(t)
	regs.Words[cpuPC] = 02000
	regs.Words[cpuR2] = 012345
	mem.Words[02000>>1] = 000001 // WAIT
	got := cpu.Step()
	if got.Status != CPUWait || got.PC != 02002 || got.IR != 000001 {
		t.Fatalf("wait = %+v", got)
	}
	if regs.Words[cpuR2] != 012345 {
		t.Fatalf("WAIT mutated r2=%06o", regs.Words[cpuR2])
	}
	if counts := cpu.Bus().Counts(); counts.DATI != 1 {
		t.Fatalf("WAIT fetch accounting = %+v", counts)
	}
}

func TestCPUSOBCommitsOneInstructionAtATime(t *testing.T) {
	cpu, regs, mem := newCPU(t)
	regs.Words[cpuPC] = 03000
	regs.Words[cpuR1] = 2
	mem.Words[03000>>1] = 077102 // SOB R1,2
	got := cpu.Step()
	if got.Status != CPUComplete || regs.Words[cpuR1] != 1 || regs.Words[cpuPC] != 02776 || got.ModeledNS != 2360 {
		t.Fatalf("SOB taken result=%+v r1=%06o pc=%06o", got, regs.Words[cpuR1], regs.Words[cpuPC])
	}
	// Put another SOB at the branch target. This is a separate transaction.
	mem.Words[02776>>1] = 077102
	got = cpu.Step()
	if got.Status != CPUComplete || regs.Words[cpuR1] != 0 || regs.Words[cpuPC] != 03000 || got.ModeledNS != 2040 {
		t.Fatalf("SOB not result=%+v r1=%06o pc=%06o", got, regs.Words[cpuR1], regs.Words[cpuPC])
	}
}

func BenchmarkCPUSingleInstructionINC(b *testing.B) {
	cpu, regs, mem := newCPU(b)
	// A ring of INC R1 instructions; reset PC after each step so the benchmark
	// measures one independently committed instruction without introducing an
	// artificial multi-instruction transaction.
	mem.Words[0] = 005201
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		regs.Words[cpuPC] = 0
		if got := cpu.Step(); got.Status != CPUComplete {
			b.Fatal(got)
		}
	}
}

func TestCPURunStopsAtNativeWAITBoundary(t *testing.T) {
	cpu, regs, mem := newCPU(t)
	regs.Words[cpuPC] = 0
	mem.Words[0] = 005201 // INC R1
	mem.Words[1] = 005201 // INC R1
	mem.Words[2] = 000001 // WAIT
	got := cpu.Run(10)
	if got.Completed != 3 || got.Status != CPUWait || regs.Words[cpuR1] != 2 || regs.Words[cpuPC] != 6 {
		t.Fatalf("run boundary result=%+v r1=%06o pc=%06o", got, regs.Words[cpuR1], regs.Words[cpuPC])
	}
	if counts := cpu.Bus().Counts(); counts.DATI != 3 {
		t.Fatalf("run bus counts = %+v", counts)
	}
}

func BenchmarkCPURunIndependentInstructions(b *testing.B) {
	cpu, regs, mem := newCPU(b)
	for i := range mem.Words {
		mem.Words[i] = 005201 // INC R1
	}
	const chunk = 1024
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		regs.Words[cpuPC] = 0
		if got := cpu.Run(chunk); got.Completed != chunk || got.Status != CPUComplete {
			b.Fatal(got)
		}
	}
}

func TestCPUManagedFetchAndImmediateReadUseKT11PerReference(t *testing.T) {
	regs := &value.FixedStore{Kind: "word", Words: make([]uint16, cpuRegisterWords)}
	mem := &value.FixedStore{Kind: "word", Words: make([]uint16, 32768)}
	var ms KT11State
	ms.SR0 = ktSR0Enable
	// VA page 0 -> PA block 0200, full upward RW page.
	ms.KPAR[0] = 0000200
	ms.KPDR[0] = 0077406
	mmu := NewKT11(ms)
	cpu, err := NewCPUCoreManaged(regs, mem, mmu)
	if err != nil {
		t.Fatal(err)
	}
	regs.Words[cpuPC] = 01000
	paFetch := (uint32(0000200) << 6) + 01000
	paImm := (uint32(0000200) << 6) + 01002
	mem.Words[paFetch>>1] = 012702 // MOV #word,R2
	mem.Words[paImm>>1] = 065432
	got := cpu.Step()
	if got.Status != CPUComplete || regs.Words[cpuR2] != 065432 || regs.Words[cpuPC] != 01004 {
		t.Fatalf("managed result=%+v r2=%06o pc=%06o", got, regs.Words[cpuR2], regs.Words[cpuPC])
	}
	ks := mmu.State()
	if ks.Translations != 2 || ks.SR2 != 01000 || ks.LastVA != 01002 || ks.LastAccess != AccessRead {
		t.Fatalf("managed mmu state=%+v", ks)
	}
}

func TestCPUWAITCommitsKT11FetchState(t *testing.T) {
	regs := &value.FixedStore{Kind: "word", Words: make([]uint16, cpuRegisterWords)}
	mem := &value.FixedStore{Kind: "word", Words: make([]uint16, 32768)}
	var ms KT11State
	ms.SR0 = ktSR0Enable
	ms.KPAR[0] = 0
	ms.KPDR[0] = 0077406
	mmu := NewKT11(ms)
	cpu, err := NewCPUCoreManaged(regs, mem, mmu)
	if err != nil {
		t.Fatal(err)
	}
	regs.Words[cpuPC] = 0200
	mem.Words[0200>>1] = 000001
	got := cpu.Step()
	if got.Status != CPUWait {
		t.Fatalf("result=%+v", got)
	}
	after := mmu.State()
	if after.Translations != 1 || after.SR2 != 0200 || after.LastAccess != AccessFetch {
		t.Fatalf("MMU fetch not committed: %+v", after)
	}
}

func TestCPUOpcodeSpaceNeverFallsBack(t *testing.T) {
	cpu, regs, mem := newCPU(t)
	for raw := 0; raw <= 0xffff; raw++ {
		for r := 0; r < 8; r++ {
			regs.Words[r] = 02000
		}
		regs.Words[cpuPC] = 01000
		regs.Words[cpuSP] = 04000
		regs.Words[cpuPSW] = 0
		// Safe trap vectors and stack contents. Encodings not belonging to the
		// configured 11/40 trap architecturally rather than leaving realization.
		for _, v := range []uint16{vectorBus, vectorReserved, vectorBPT, vectorIOT, vectorEMT, vectorTrap, vectorMMU} {
			mem.Words[v>>1] = 01200
			mem.Words[(v+2)>>1] = 0
		}
		mem.Words[01000>>1] = uint16(raw)
		mem.Words[01002>>1] = 0
		got := cpu.Step()
		if got.Status == CPUUnsupported {
			t.Fatalf("opcode %06o escaped realization: %+v", raw, got)
		}
		if got.Status == CPUFatal {
			t.Fatalf("opcode %06o caused fatal realization failure: %+v", raw, got)
		}
	}
}

func TestCPUDirectALUMatchesGate1Vectors(t *testing.T) {
	checkFlags := func(name string, p uint16, n, z, v, c bool) {
		t.Helper()
		if pswFlag(p, pswN) != n || pswFlag(p, pswZ) != z || pswFlag(p, pswV) != v || pswFlag(p, pswC) != c {
			t.Fatalf("%s flags=%04b want N%v Z%v V%v C%v", name, p&017, n, z, v, c)
		}
	}
	_, p, _ := aluDouble(000003, 3, 0100001, 0177777)
	checkFlags("BIT", p, true, false, false, true)
	r, p, _ := aluDouble(000003, 4, 0000377, 0177777)
	if r != 0177400 {
		t.Fatalf("BIC=%06o", r)
	}
	checkFlags("BIC", p, true, false, false, true)
	r, p, _ = aluDouble(000003, 5, 0100000, 0000001)
	if r != 0100001 {
		t.Fatalf("BIS=%06o", r)
	}
	checkFlags("BIS", p, true, false, false, true)
	r, p, _ = aluDouble(0, 6, 1, 0177777)
	if r != 0 {
		t.Fatalf("ADD carry=%06o", r)
	}
	checkFlags("ADD carry", p, false, true, false, true)
	r, p, _ = aluDouble(0, 6, 1, 0077777)
	if r != 0100000 {
		t.Fatalf("ADD ov=%06o", r)
	}
	checkFlags("ADD ov", p, true, false, true, false)
	r, p, _ = aluDouble(0, 14, 1, 0)
	if r != 0177777 {
		t.Fatalf("SUB borrow=%06o", r)
	}
	checkFlags("SUB borrow", p, true, false, false, true)
	r, p, _ = aluDouble(0, 14, 1, 0100000)
	if r != 0077777 {
		t.Fatalf("SUB ov=%06o", r)
	}
	checkFlags("SUB ov", p, false, false, true, false)
	r, p, _ = aluSingle(1, 0055, 0177777, false)
	if r != 0 {
		t.Fatalf("ADC=%06o", r)
	}
	checkFlags("ADC", p, false, true, false, true)
	r, p, _ = aluSingle(1, 0056, 0, false)
	if r != 0177777 {
		t.Fatalf("SBC=%06o", r)
	}
	checkFlags("SBC", p, true, false, false, false)
}

func TestCPUControlAndEISGate1Witnesses(t *testing.T) {
	cpu, regs, mem := newCPU(t)
	// JSR R5,(R0): fetch PC is 001000, post-fetch PC 001002.
	regs.Words[cpuPC] = 001000
	regs.Words[cpuSP] = 002000
	regs.Words[cpuR0] = 003000
	regs.Words[cpuR5] = 012345
	mem.Words[001000>>1] = 004510
	got := cpu.Step()
	if got.Status != CPUComplete || regs.Words[cpuSP] != 001776 || regs.Words[cpuR5] != 001002 || regs.Words[cpuPC] != 003000 || mem.Words[001776>>1] != 012345 {
		t.Fatalf("JSR got=%+v sp=%06o r5=%06o pc=%06o saved=%06o", got, regs.Words[cpuSP], regs.Words[cpuR5], regs.Words[cpuPC], mem.Words[001776>>1])
	}

	// MUL R0,R2: -3 * 2 => FFFF:FFFA in R0:R1.
	regs.Words[cpuPC] = 001100
	regs.Words[cpuR0] = 0177775
	regs.Words[cpuR2] = 2
	regs.Words[cpuPSW] = 017
	mem.Words[001100>>1] = 0070002
	got = cpu.Step()
	if got.Status != CPUComplete || regs.Words[cpuR0] != 0177777 || regs.Words[cpuR1] != 0177772 {
		t.Fatalf("MUL got=%+v r0=%06o r1=%06o psw=%06o", got, regs.Words[cpuR0], regs.Words[cpuR1], regs.Words[cpuPSW])
	}
	if !pswFlag(regs.Words[cpuPSW], pswN) || pswFlag(regs.Words[cpuPSW], pswZ|pswV|pswC) {
		t.Fatalf("MUL flags=%06o", regs.Words[cpuPSW])
	}

	// ASHC odd-R right shift is the 11/40 16-bit rotate behavior.
	regs.Words[cpuPC] = 001200
	regs.Words[cpuR1] = 1
	regs.Words[cpuR2] = 000077
	regs.Words[cpuPSW] = 0
	mem.Words[001200>>1] = 0073102
	got = cpu.Step()
	if got.Status != CPUComplete || regs.Words[cpuR1] != 0100000 || !pswFlag(regs.Words[cpuPSW], pswC) {
		t.Fatalf("ASHC got=%+v r1=%06o psw=%06o", got, regs.Words[cpuR1], regs.Words[cpuPSW])
	}
}

func TestCPUInterpretedEndpointYieldResumeStaysInsideInstruction(t *testing.T) {
	cpu, regs, mem := newCPU(t)
	reg, err := cpu.Bus().RegisterInterpreted(0777560, 0777561)
	if err != nil {
		t.Fatal(err)
	}
	regs.Words[cpuPC] = 01000
	regs.Words[cpuR1] = 0177560
	mem.Words[01000>>1] = 011100 // MOV (R1),R0

	first := cpu.Step()
	if first.Status != CPUYield || first.External.Cycle != DATI || first.External.Address != 0777560 || first.External.Endpoint != uint32(reg.IDs[DATI]) {
		t.Fatalf("yield = %+v", first)
	}
	if regs.Words[cpuPC] != 01000 || regs.Words[cpuR0] != 0 {
		t.Fatalf("yield committed CPU state pc=%06o r0=%06o", regs.Words[cpuPC], regs.Words[cpuR0])
	}
	got := cpu.Resume(0123456, true)
	if got.Status != CPUComplete || regs.Words[cpuPC] != 01002 || regs.Words[cpuR0] != 0123456 {
		t.Fatalf("resume=%+v pc=%06o r0=%06o", got, regs.Words[cpuPC], regs.Words[cpuR0])
	}
	if cpu.Bus().Counts().DATI != 2 { // instruction fetch + external read
		t.Fatalf("counts=%+v", cpu.Bus().Counts())
	}
}

func TestCPUInterruptAcceptedInsideRealization(t *testing.T) {
	cpu, regs, mem := newCPU(t)
	regs.Words[cpuPC] = 01000
	regs.Words[cpuSP] = 04000
	regs.Words[cpuPSW] = 0
	mem.Words[000060>>1] = 02000
	mem.Words[000062>>1] = 0
	mem.Words[02000>>1] = 005201 // INC R1 in handler
	cpu.SetInterrupt(4, 000060)
	got := cpu.Step()
	if got.Status != CPUComplete || regs.Words[cpuPC] != 02002 || regs.Words[cpuR1] != 1 {
		t.Fatalf("interrupt step=%+v pc=%06o r1=%06o", got, regs.Words[cpuPC], regs.Words[cpuR1])
	}
	if level, vector := cpu.PendingInterrupt(); level != -1 || vector != 0 {
		t.Fatalf("interrupt still pending level=%d vector=%06o", level, vector)
	}
	if regs.Words[cpuSP] != 03774 || mem.Words[03776>>1] != 0 || mem.Words[03774>>1] != 01000 {
		t.Fatalf("trap stack sp=%06o ps=%06o pc=%06o", regs.Words[cpuSP], mem.Words[03776>>1], mem.Words[03774>>1])
	}
}

func TestCPUWAITWakesOnInterruptInsideRealization(t *testing.T) {
	cpu, regs, mem := newCPU(t)
	regs.Words[cpuPC] = 01000
	regs.Words[cpuSP] = 04000
	mem.Words[01000>>1] = 000001 // WAIT
	if got := cpu.Step(); got.Status != CPUWait {
		t.Fatalf("wait=%+v", got)
	}
	mem.Words[000060>>1] = 02000
	mem.Words[000062>>1] = 0
	mem.Words[02000>>1] = 005202 // INC R2
	cpu.SetInterrupt(4, 000060)
	got := cpu.Step()
	if got.Status != CPUComplete || regs.Words[cpuR2] != 1 || regs.Words[cpuPC] != 02002 {
		t.Fatalf("wake=%+v r2=%06o pc=%06o", got, regs.Words[cpuR2], regs.Words[cpuPC])
	}
}

func TestCPUTraceTrapInsideRealization(t *testing.T) {
	cpu, regs, mem := newCPU(t)
	regs.Words[cpuPC] = 01000
	regs.Words[cpuSP] = 04000
	regs.Words[cpuPSW] = 000020  // T
	mem.Words[01000>>1] = 005201 // INC R1
	mem.Words[vectorBPT>>1] = 02000
	mem.Words[(vectorBPT+2)>>1] = 0
	got := cpu.Step()
	if got.Status != CPUComplete || got.TrapVector != vectorBPT || regs.Words[cpuPC] != 02000 || regs.Words[cpuR1] != 1 {
		t.Fatalf("trace=%+v pc=%06o r1=%06o", got, regs.Words[cpuPC], regs.Words[cpuR1])
	}
}

func TestCPUYieldReplayDoesNotDuplicateDirectCoreWrite(t *testing.T) {
	cpu, regs, mem := newCPU(t)
	if _, err := cpu.Bus().RegisterInterpreted(0777000, 0777775); err != nil {
		t.Fatal(err)
	}
	regs.Words[cpuPC] = 01000
	regs.Words[cpuR1] = 02000
	regs.Words[cpuSP] = 0177562
	regs.Words[cpuPSW] = 000020  // trace, so trap entry follows the INC
	mem.Words[01000>>1] = 005211 // INC (R1)
	mem.Words[02000>>1] = 1
	mem.Words[vectorBPT>>1] = 03000
	mem.Words[(vectorBPT+2)>>1] = 0

	r := cpu.Step()
	if r.Status != CPUYield || mem.Words[02000>>1] != 1 {
		t.Fatalf("first yield=%+v memory=%06o", r, mem.Words[02000>>1])
	}
	r = cpu.Resume(0, true)
	if r.Status != CPUYield || mem.Words[02000>>1] != 1 {
		t.Fatalf("second yield=%+v memory=%06o", r, mem.Words[02000>>1])
	}
	r = cpu.Resume(0, true)
	if r.Status != CPUComplete || mem.Words[02000>>1] != 2 || regs.Words[cpuPC] != 03000 {
		t.Fatalf("complete=%+v memory=%06o pc=%06o", r, mem.Words[02000>>1], regs.Words[cpuPC])
	}
}
