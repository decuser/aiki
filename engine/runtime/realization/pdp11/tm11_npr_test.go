package pdp11

import "testing"

func TestTMNPRTapeToCorePreservesByteCycles(t *testing.T) {
	bus, _ := NewBus()
	mem := make([]uint16, 8192)
	core, _ := NewCoreMemory(mem)
	if _, err := core.Register(bus, 0); err != nil {
		t.Fatal(err)
	}
	npr := NewTMNPRTapeToBus(bus, 0100, 0177774, []byte{1, 2, 3, 4, 5, 6})
	r := npr.Run()
	if r.Status != TMNPRComplete || r.Transferred != 4 || r.Address != 0104 || r.BRC != 0 {
		t.Fatalf("result %+v", r)
	}
	if mem[040] != 001001 || mem[041] != 002003 {
		t.Fatalf("memory %06o %06o", mem[040], mem[041])
	}
	if got := bus.Counts().DATOB; got != 4 {
		t.Fatalf("DATOB=%d want 4", got)
	}
}

func TestTMNPRCoreToTapePreservesByteCycles(t *testing.T) {
	bus, _ := NewBus()
	mem := make([]uint16, 8192)
	mem[040] = 001001
	mem[041] = 002003
	core, _ := NewCoreMemory(mem)
	if _, err := core.Register(bus, 0); err != nil {
		t.Fatal(err)
	}
	npr := NewTMNPRBusToTape(bus, 0100, 0177774)
	r := npr.Run()
	if r.Status != TMNPRComplete || string(r.Bytes) != string([]byte{1, 2, 3, 4}) {
		t.Fatalf("result %+v bytes=%v", r, r.Bytes)
	}
	if got := bus.Counts().DATI; got != 4 {
		t.Fatalf("DATI=%d want 4", got)
	}
}

func BenchmarkTMNPRTapeToCore512(b *testing.B) {
	bus, _ := NewBus()
	mem := make([]uint16, 32768)
	core, _ := NewCoreMemory(mem)
	_, _ = core.Register(bus, 0)
	data := make([]byte, 512)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		npr := NewTMNPRTapeToBus(bus, 01000, 0177000, data)
		r := npr.Run()
		if r.Status != TMNPRComplete {
			b.Fatal(r.Status)
		}
	}
}
