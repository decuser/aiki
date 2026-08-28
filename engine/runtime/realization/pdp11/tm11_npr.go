package pdp11

// TM11 NPR realization. This is deliberately a byte-transfer engine, not a
// bulk DMA semantic. One call may execute many bytes without crossing the Aiki
// evaluator, but every byte is still one architectural UNIBUS DATI/DATOB
// cycle and the controller address/count advances only after that cycle
// completes successfully.

type TMNPRDirection uint8

const (
	TMTapeToBus TMNPRDirection = iota
	TMBusToTape
)

const tm11Master MasterID = 2

type TMNPRStatus uint8

const (
	TMNPRComplete TMNPRStatus = iota
	TMNPRYield
	TMNPRNXM
	TMNPRRejected
)

type TMNPRExternal struct {
	Cycle    Cycle
	Address  uint32
	Data     uint16
	Endpoint uint32
	Offset   uint32
}

type TMNPRResult struct {
	Status      TMNPRStatus
	Transferred uint32
	Address     uint32
	BRC         uint16
	Bytes       []byte
	External    TMNPRExternal
}

type TMNPR struct {
	bus        *Bus
	direction  TMNPRDirection
	address    uint32
	brc        uint16
	input      []byte
	output     []byte
	limit      uint32
	moved      uint32
	pending    bool
	pendingBus BusState
	external   TMNPRExternal
}

func tmCountLeft(brc uint16) uint32 {
	if brc == 0 {
		return 65536
	}
	return 65536 - uint32(brc)
}

func NewTMNPRTapeToBus(bus *Bus, address uint32, brc uint16, data []byte) *TMNPR {
	limit := uint32(len(data))
	if room := tmCountLeft(brc); limit > room {
		limit = room
	}
	return &TMNPR{bus: bus, direction: TMTapeToBus, address: address & addressMask, brc: brc, input: data, limit: limit}
}

func NewTMNPRBusToTape(bus *Bus, address uint32, brc uint16) *TMNPR {
	limit := tmCountLeft(brc)
	return &TMNPR{bus: bus, direction: TMBusToTape, address: address & addressMask, brc: brc, output: make([]byte, 0, limit), limit: limit}
}

func (t *TMNPR) Run() TMNPRResult {
	if t.pending {
		return t.result(TMNPRYield)
	}
	for t.moved < t.limit {
		cycle, data := t.currentRequest()
		before := t.bus.Snapshot()
		r := t.bus.Cycle(tm11Master, cycle, t.address, data)
		switch r.Status {
		case Complete:
			t.accept(r.Data)
		case Yield:
			// Cycle counts the asserted transfer before discovering an interpreted
			// endpoint. Restore the pre-cycle state; Resume completes the same
			// transfer exactly once through CompleteExternal.
			t.bus.Restore(before)
			t.pending = true
			t.pendingBus = before
			t.external = TMNPRExternal{Cycle: cycle, Address: t.address, Data: data, Endpoint: uint32(r.Endpoint), Offset: r.Offset}
			return t.result(TMNPRYield)
		case NoResponse:
			return t.result(TMNPRNXM)
		default:
			return t.result(TMNPRRejected)
		}
	}
	return t.result(TMNPRComplete)
}

func (t *TMNPR) Resume(response uint16, ack bool) TMNPRResult {
	if !t.pending {
		return t.result(TMNPRRejected)
	}
	e := t.external
	t.bus.Restore(t.pendingBus)
	r := t.bus.CompleteExternal(tm11Master, e.Cycle, e.Address, e.Data, response, ack)
	t.pending = false
	if r.Status == Complete {
		t.accept(r.Data)
		return t.Run()
	}
	if r.Status == NoResponse {
		return t.result(TMNPRNXM)
	}
	return t.result(TMNPRRejected)
}

func (t *TMNPR) currentRequest() (Cycle, uint16) {
	if t.direction == TMBusToTape {
		return DATI, 0
	}
	b := uint16(t.input[t.moved])
	if t.address&1 != 0 {
		b <<= 8
	}
	return DATOB, b
}

func (t *TMNPR) accept(busData uint16) {
	if t.direction == TMBusToTape {
		if t.address&1 != 0 {
			t.output = append(t.output, byte(busData>>8))
		} else {
			t.output = append(t.output, byte(busData))
		}
	}
	t.address = (t.address + 1) & addressMask
	t.brc++
	t.moved++
}

func (t *TMNPR) result(status TMNPRStatus) TMNPRResult {
	out := TMNPRResult{Status: status, Transferred: t.moved, Address: t.address, BRC: t.brc, External: t.external}
	if t.direction == TMBusToTape {
		out.Bytes = t.output
	}
	return out
}
