package pdp11

import "testing"

func TestRKNPRDiskToCorePreservesWordCycles(t *testing.T) {
	bus, _ := NewBus()
	mem := make([]uint16, 8192)
	core, _ := NewCoreMemory(mem)
	if _, err := core.Register(bus, 0); err != nil {
		t.Fatal(err)
	}
	sector := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	npr := NewRKNPR(bus, RKDiskToBus, 0100, 0177776, false, sector, 2)
	r := npr.Run()
	if r.Status != RKNPRComplete || r.Transferred != 2 || r.Address != 0104 || r.WC != 0 {
		t.Fatalf("result %+v", r)
	}
	if mem[040] != 001001 || mem[041] != 002003 {
		t.Fatalf("memory %06o %06o", mem[040], mem[041])
	}
	if r.LastData != 002003 {
		t.Fatalf("last data %06o", r.LastData)
	}
	if got := bus.Counts().DATO; got != 2 {
		t.Fatalf("DATO=%d want 2", got)
	}
}

func TestRKNPRCoreToDiskPreservesWordCycles(t *testing.T) {
	bus, _ := NewBus()
	mem := make([]uint16, 8192)
	mem[040] = 001001
	mem[041] = 002003
	core, _ := NewCoreMemory(mem)
	if _, err := core.Register(bus, 0); err != nil {
		t.Fatal(err)
	}
	npr := NewRKNPR(bus, RKBusToDisk, 0100, 0177776, false, make([]byte, 8), 2)
	r := npr.Run()
	if r.Status != RKNPRComplete || r.Transferred != 2 || r.Address != 0104 || r.WC != 0 {
		t.Fatalf("result %+v", r)
	}
	want := []byte{1, 2, 3, 4, 0, 0, 0, 0}
	if string(r.Bytes) != string(want) {
		t.Fatalf("bytes=%v want=%v", r.Bytes, want)
	}
	if r.LastData != 002003 {
		t.Fatalf("last data %06o", r.LastData)
	}
	if got := bus.Counts().DATI; got != 2 {
		t.Fatalf("DATI=%d want 2", got)
	}
}

func TestRKNPRWriteCheckComparesEachWord(t *testing.T) {
	bus, _ := NewBus()
	mem := make([]uint16, 8192)
	mem[040] = 001001
	mem[041] = 077777
	core, _ := NewCoreMemory(mem)
	if _, err := core.Register(bus, 0); err != nil {
		t.Fatal(err)
	}
	npr := NewRKNPR(bus, RKWriteCheck, 0100, 0177776, false, []byte{1, 2, 3, 4}, 2)
	r := npr.Run()
	if r.Status != RKNPRComplete || !r.Mismatch || r.Transferred != 2 {
		t.Fatalf("result %+v", r)
	}
	if r.LastData != 002003 {
		t.Fatalf("last data %06o", r.LastData)
	}
	if got := bus.Counts().DATI; got != 2 {
		t.Fatalf("DATI=%d want 2", got)
	}
}

func TestRKNPRInhibitBusAddressStillAdvancesWordCount(t *testing.T) {
	bus, _ := NewBus()
	mem := make([]uint16, 8192)
	core, _ := NewCoreMemory(mem)
	if _, err := core.Register(bus, 0); err != nil {
		t.Fatal(err)
	}
	npr := NewRKNPR(bus, RKDiskToBus, 0100, 0177776, true, []byte{1, 2, 3, 4}, 2)
	r := npr.Run()
	if r.Status != RKNPRComplete || r.Address != 0100 || r.WC != 0 || r.Transferred != 2 {
		t.Fatalf("result %+v", r)
	}
	if mem[040] != 002003 {
		t.Fatalf("same address should contain final word, got %06o", mem[040])
	}
}

func TestRKNPRNXMPreservesSuccessfulWordProgress(t *testing.T) {
	bus, _ := NewBus()
	mem := make([]uint16, 8192)
	core, _ := NewCoreMemory(mem)
	if _, err := core.Register(bus, 0); err != nil {
		t.Fatal(err)
	}
	npr := NewRKNPR(bus, RKDiskToBus, 037776, 0177776, false, []byte{1, 2, 3, 4}, 2)
	r := npr.Run()
	if r.Status != RKNPRNXM || r.Transferred != 1 || r.Address != 040000 || r.WC != 0177777 {
		t.Fatalf("result %+v", r)
	}
	if mem[8191] != 001001 {
		t.Fatalf("first word did not commit: %06o", mem[8191])
	}
	if got := bus.Counts(); got.DATO != 2 || got.Timeouts != 1 {
		t.Fatalf("counts %+v", got)
	}
}

func BenchmarkRKNPRDiskToCore256(b *testing.B) {
	bus, _ := NewBus()
	mem := make([]uint16, 32768)
	core, _ := NewCoreMemory(mem)
	_, _ = core.Register(bus, 0)
	sector := make([]byte, 512)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		npr := NewRKNPR(bus, RKDiskToBus, 01000, 0177400, false, sector, 256)
		r := npr.Run()
		if r.Status != RKNPRComplete {
			b.Fatal(r.Status)
		}
	}
}
