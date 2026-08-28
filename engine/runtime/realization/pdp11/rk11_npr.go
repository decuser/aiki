package pdp11

// RK11 NPR realization. One invocation may execute a sector-sized span without
// crossing the Aiki evaluator, but every word remains one architectural UNIBUS
// DATI/DATO cycle. RKBA/MEX/RKWC advance only after a successful bus cycle.

type RKNPRMode uint8

const (
	RKDiskToBus RKNPRMode = iota
	RKBusToDisk
	RKWriteCheck
)

const rk11Master MasterID = 3

type RKNPRStatus uint8

const (
	RKNPRComplete RKNPRStatus = iota
	RKNPRYield
	RKNPRNXM
	RKNPRRejected
)

type RKNPRExternal struct {
	Cycle    Cycle
	Address  uint32
	Data     uint16
	Endpoint uint32
	Offset   uint32
}

type RKNPRResult struct {
	Status      RKNPRStatus
	Transferred uint32
	Address     uint32
	WC          uint16
	Bytes       []byte
	Mismatch    bool
	LastData    uint16
	External    RKNPRExternal
}

type RKNPR struct {
	bus        *Bus
	mode       RKNPRMode
	address    uint32
	wc         uint16
	inhibitBA  bool
	sector     []byte
	limit      uint32
	moved      uint32
	mismatch   bool
	lastData   uint16
	pending    bool
	pendingBus BusState
	external   RKNPRExternal
}

func NewRKNPR(bus *Bus, mode RKNPRMode, address uint32, wc uint16, inhibitBA bool, sector []byte, words uint32) *RKNPR {
	sectorView := sector
	if mode == RKBusToDisk {
		sectorView = make([]byte, len(sector))
		copy(sectorView, sector)
	}
	maxWords := uint32(len(sectorView) / 2)
	if words > maxWords {
		words = maxWords
	}
	return &RKNPR{bus: bus, mode: mode, address: address & addressMask, wc: wc, inhibitBA: inhibitBA, sector: sectorView, limit: words}
}

func (r *RKNPR) Run() RKNPRResult {
	if r.pending {
		return r.result(RKNPRYield)
	}
	for r.moved < r.limit {
		cycle, data := r.currentRequest()
		before := r.bus.Snapshot()
		res := r.bus.Cycle(rk11Master, cycle, r.address, data)
		switch res.Status {
		case Complete:
			r.accept(res.Data)
		case Yield:
			r.bus.Restore(before)
			r.pending = true
			r.pendingBus = before
			r.external = RKNPRExternal{Cycle: cycle, Address: r.address, Data: data, Endpoint: uint32(res.Endpoint), Offset: res.Offset}
			return r.result(RKNPRYield)
		case NoResponse:
			return r.result(RKNPRNXM)
		default:
			return r.result(RKNPRRejected)
		}
	}
	return r.result(RKNPRComplete)
}

func (r *RKNPR) Resume(response uint16, ack bool) RKNPRResult {
	if !r.pending {
		return r.result(RKNPRRejected)
	}
	e := r.external
	r.bus.Restore(r.pendingBus)
	res := r.bus.CompleteExternal(rk11Master, e.Cycle, e.Address, e.Data, response, ack)
	r.pending = false
	if res.Status == Complete {
		r.accept(res.Data)
		return r.Run()
	}
	if res.Status == NoResponse {
		return r.result(RKNPRNXM)
	}
	return r.result(RKNPRRejected)
}

func (r *RKNPR) currentRequest() (Cycle, uint16) {
	off := r.moved * 2
	word := uint16(r.sector[off]) | uint16(r.sector[off+1])<<8
	if r.mode == RKDiskToBus {
		return DATO, word
	}
	return DATI, 0
}

func (r *RKNPR) accept(busData uint16) {
	off := r.moved * 2
	diskWord := uint16(r.sector[off]) | uint16(r.sector[off+1])<<8
	switch r.mode {
	case RKDiskToBus:
		r.lastData = diskWord
	case RKBusToDisk:
		r.sector[off] = byte(busData)
		r.sector[off+1] = byte(busData >> 8)
		r.lastData = busData
	case RKWriteCheck:
		r.lastData = diskWord
		if busData != diskWord {
			r.mismatch = true
		}
	}
	if !r.inhibitBA {
		r.address = (r.address + 2) & addressMask
	}
	r.wc++
	r.moved++
}

func (r *RKNPR) result(status RKNPRStatus) RKNPRResult {
	out := RKNPRResult{Status: status, Transferred: r.moved, Address: r.address, WC: r.wc, Mismatch: r.mismatch, LastData: r.lastData, External: r.external}
	if r.mode == RKBusToDisk {
		out.Bytes = r.sector
	}
	return out
}
