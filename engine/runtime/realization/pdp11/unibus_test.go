package pdp11

import (
	"aiki/engine/semantics/value"
	"testing"
)

func newBusCore(t *testing.T) (*Bus, *CoreMemory, Registration) {
	t.Helper()
	bus, err := NewBus()
	if err != nil {
		t.Fatal(err)
	}
	words := make([]uint16, 32768)
	core, err := NewCoreMemory(words)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := core.Register(bus, 0)
	if err != nil {
		t.Fatal(err)
	}
	return bus, core, reg
}

func TestCoreCyclesMatchReferenceSemantics(t *testing.T) {
	bus, core, _ := newBusCore(t)
	core.words[0100>>1] = 0123456

	r := bus.Cycle(1, DATI, 0100, 0)
	if r.Status != Complete || r.Data != 0123456 {
		t.Fatalf("DATI = %+v", r)
	}
	s := core.State()
	if s.Reads != 1 || s.Writes != 0 || s.LastCycle != DATI || s.LastAddr != 0100 || s.LastData != 0123456 || s.Paused {
		t.Fatalf("DATI state = %+v", s)
	}

	r = bus.Cycle(1, DATIP, 0100, 0)
	if r.Status != Complete || r.Data != 0123456 {
		t.Fatalf("DATIP = %+v", r)
	}
	s = core.State()
	if !s.Paused || s.PauseAddr != 0100 || s.Reads != 2 || s.LastCycle != DATIP {
		t.Fatalf("DATIP state = %+v", s)
	}
	if m, ok := bus.PauseMaster(); !ok || m != 1 {
		t.Fatalf("bus DATIP pause = %d,%v", m, ok)
	}

	// DATIP requires same-master DATO/B on the bus and same-word DATO/B in core.
	if got := bus.Cycle(2, DATO, 0100, 0777); got.Status != Rejected {
		t.Fatalf("other-master write = %+v", got)
	}
	if got := bus.Cycle(1, DATO, 0102, 0777); got.Status != Rejected {
		t.Fatalf("other-word write = %+v", got)
	}
	if got := bus.Cycle(1, DATO, 0100, 0777); got.Status != Complete {
		t.Fatalf("matching DATO = %+v", got)
	}
	if core.words[0100>>1] != 0777 {
		t.Fatalf("DATO word = %06o", core.words[0100>>1])
	}
	if _, ok := bus.PauseMaster(); ok {
		t.Fatal("bus pause not cleared")
	}

	core.words[0200>>1] = 0123456
	if got := bus.Cycle(1, DATOB, 0200, 0000255); got.Status != Complete {
		t.Fatalf("low DATOB = %+v", got)
	}
	if core.words[0200>>1] != 0123655 {
		t.Fatalf("low DATOB word = %06o", core.words[0200>>1])
	}
	if got := bus.Cycle(1, DATOB, 0201, 0123400); got.Status != Complete {
		t.Fatalf("high DATOB = %+v", got)
	}
	if core.words[0200>>1] != 0123655 { // high byte 0123 replaces same existing 0123
		t.Fatalf("high DATOB word = %06o", core.words[0200>>1])
	}

	s = core.State()
	if s.Reads != 2 || s.Writes != 3 || s.ByteWrites != 2 {
		t.Fatalf("counts = %+v", s)
	}
	bc := bus.Counts()
	// Two rejected cycles never asserted. Five completed cycles did.
	if bc.DATI != 1 || bc.DATIP != 1 || bc.DATO != 2 || bc.DATOB != 2 || bc.Timeouts != 0 {
		t.Fatalf("bus counts = %+v", bc)
	}
}

func TestNoResponseCountsAssertedCycleAndTimeout(t *testing.T) {
	bus, err := NewBus()
	if err != nil {
		t.Fatal(err)
	}
	r := bus.Cycle(1, DATI, 0123456, 0)
	if r.Status != NoResponse {
		t.Fatalf("result = %+v", r)
	}
	c := bus.Counts()
	if c.DATI != 1 || c.Timeouts != 1 {
		t.Fatalf("counts = %+v", c)
	}
}

func TestPhysicalLineProjectionTrace(t *testing.T) {
	bus, core, _ := newBusCore(t)
	core.words[4] = 065432
	base := Lines(0).WithINIT(true).WithACLO(true).WithNPR(true)
	bus.lines = base
	var tr Trace
	r := bus.CycleTrace(1, DATI, 010, 0, &tr)
	if r.Status != Complete || tr.Count != 4 {
		t.Fatalf("result=%+v trace=%+v", r, tr)
	}
	if !tr.Lines[0].MSYN() || tr.Lines[0].SSYN() || tr.Lines[0].Address() != 010 || tr.Lines[0].Cycle() != DATI {
		t.Fatalf("assert lines=%056b", tr.Lines[0])
	}
	if !tr.Lines[1].MSYN() || !tr.Lines[1].SSYN() || tr.Lines[1].Data() != 065432 {
		t.Fatalf("ack lines=%056b", tr.Lines[1])
	}
	if tr.Lines[2].MSYN() || !tr.Lines[2].SSYN() {
		t.Fatalf("master release=%056b", tr.Lines[2])
	}
	if tr.Lines[3] != base {
		t.Fatalf("idle lines=%056b want=%056b", tr.Lines[3], base)
	}
	if uint64(tr.Lines[1])>>56 != 0 {
		t.Fatalf("line image exceeds 56 bits: %x", tr.Lines[1])
	}
}

func TestTopologyDetachRestoresMiss(t *testing.T) {
	bus, core, reg := newBusCore(t)
	if got := bus.Cycle(1, DATI, 0, 0); got.Status != Complete {
		t.Fatalf("before detach = %+v", got)
	}
	if err := bus.Unregister(reg); err != nil {
		t.Fatal(err)
	}
	if got := bus.Cycle(1, DATI, 0, 0); got.Status != NoResponse {
		t.Fatalf("after detach = %+v", got)
	}
	if _, err := core.Register(bus, 0); err != nil {
		t.Fatal(err)
	}
	if got := bus.Cycle(1, DATI, 0, 0); got.Status != Complete {
		t.Fatalf("after reattach = %+v", got)
	}
}

func TestInterpretedEndpointYieldsWithoutEndpointCeremony(t *testing.T) {
	bus, err := NewBus()
	if err != nil {
		t.Fatal(err)
	}
	reg, err := bus.RegisterInterpreted(0177000, 0177017)
	if err != nil {
		t.Fatal(err)
	}
	got := bus.Cycle(7, DATOB, 0177003, 0123400)
	if got.Status != Yield || got.Endpoint != reg.IDs[DATOB] || got.Offset != 3 || got.Data != 0123400 {
		t.Fatalf("yield = %+v", got)
	}
	// A yield has not committed bus accounting/state yet; the interpreted wrapper
	// will resume/commit it in a later migration cut.
	if c := bus.Counts(); c.DATOB != 1 {
		t.Fatalf("assert count = %+v", c)
	}
}

func BenchmarkBusCoreDATOB(b *testing.B) {
	bus, err := NewBus()
	if err != nil {
		b.Fatal(err)
	}
	core, err := NewCoreMemory(make([]uint16, 32768))
	if err != nil {
		b.Fatal(err)
	}
	if _, err := core.Register(bus, 0); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		address := uint32(i & 0xffff)
		data := uint16(i)
		if address&1 != 0 {
			data <<= 8
		}
		if got := bus.Cycle(1, DATOB, address, data); got.Status != Complete {
			b.Fatal(got.Status)
		}
	}
}

func TestCoreBindsFixedStoreBackingDirectly(t *testing.T) {
	// Construct the same typed backing representation used by store/ffi without
	// invoking its Aiki-facing builtin. The realization must share, not copy, it.
	store := &value.FixedStore{Kind: "word", Words: make([]uint16, 8192)}
	core, err := NewCoreMemoryFixed(store)
	if err != nil {
		t.Fatal(err)
	}
	bus, err := NewBus()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := core.Register(bus, 0); err != nil {
		t.Fatal(err)
	}
	store.Words[7] = 0123456
	if got := bus.Cycle(1, DATI, 016, 0); got.Status != Complete || got.Data != 0123456 {
		t.Fatalf("shared read = %+v", got)
	}
	if got := bus.Cycle(1, DATO, 016, 065432); got.Status != Complete {
		t.Fatalf("shared write = %+v", got)
	}
	if store.Words[7] != 065432 {
		t.Fatalf("backing copy detected: %06o", store.Words[7])
	}
}
