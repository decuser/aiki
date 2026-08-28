// Package pdp11 contains provider-private optimized realizations for the
// Experiment-005 PDP-11/40. These types preserve architectural state-machine
// contracts while deliberately avoiding the runtime decomposition of the Aiki
// reference wrappers.
package pdp11

import "aiki/engine/runtime/realization"

// Cycle is the two UNIBUS control-line bits C1:C0. Values intentionally match
// experiments/005-pdp11-40/experiment/unibus/signals.ai.
type Cycle uint8

const (
	DATI Cycle = iota
	DATIP
	DATO
	DATOB
)

const (
	addressBits = 18
	addressMask = (1 << addressBits) - 1
	dataMask    = 0xffff
)

// MasterID is an admitted numeric identity. Symbolic device names never enter
// the transfer path. Zero is reserved for no active master.
type MasterID uint16

// Packed UNIBUS physical-line image. All 56 modeled physical lines fit in one
// uint64. Operational state such as the admitted master and DATIP ownership is
// deliberately kept outside this physical projection.
//
//	00..17  A17..A00
//	18..33  D15..D00
//	34..35  C1..C0
//	36      MSYN
//	37      SSYN
//	38      PA
//	39      PB
//	40..43  BR4..BR7
//	44..47  BG4..BG7
//	48      NPR
//	49      NPG
//	50      SACK
//	51      BBSY
//	52      INTR
//	53      INIT
//	54      AC LO
//	55      DC LO
//
// The layout is a stable realization/observer contract; it is not an attempt
// to assign historical electrical pin numbers.
type Lines uint64

const (
	lineDataShift  = 18
	lineCycleShift = 34
	lineMSYN       = 1 << 36
	lineSSYN       = 1 << 37
	linePA         = 1 << 38
	linePB         = 1 << 39
	lineBR4        = 1 << 40
	lineBG4        = 1 << 44
	lineNPR        = 1 << 48
	lineNPG        = 1 << 49
	lineSACK       = 1 << 50
	lineBBSY       = 1 << 51
	lineINTR       = 1 << 52
	lineINIT       = 1 << 53
	lineACLO       = 1 << 54
	lineDCLO       = 1 << 55
)

// TransferLines projects one transfer phase into the physical-line image.
// Non-transfer arbitration/power lines are preserved from base.
func TransferLines(base Lines, cycle Cycle, address uint32, data uint16, msyn, ssyn bool) Lines {
	const transferMask = Lines(addressMask) |
		Lines(dataMask)<<lineDataShift |
		Lines(3)<<lineCycleShift |
		Lines(lineMSYN|lineSSYN)
	v := base &^ transferMask
	v |= Lines(address & addressMask)
	v |= Lines(data) << lineDataShift
	v |= Lines(cycle&3) << lineCycleShift
	if msyn {
		v |= lineMSYN
	}
	if ssyn {
		v |= lineSSYN
	}
	return v
}

func (l Lines) Address() uint32 { return uint32(l) & addressMask }
func (l Lines) Data() uint16    { return uint16((uint64(l) >> lineDataShift) & dataMask) }
func (l Lines) Cycle() Cycle    { return Cycle((uint64(l) >> lineCycleShift) & 3) }
func (l Lines) MSYN() bool      { return uint64(l)&lineMSYN != 0 }
func (l Lines) SSYN() bool      { return uint64(l)&lineSSYN != 0 }

// The remaining physical lines are manipulated as packed bits so observation
// never requires a second object graph.
func (l Lines) WithINIT(on bool) Lines { return l.with(lineINIT, on) }
func (l Lines) WithACLO(on bool) Lines { return l.with(lineACLO, on) }
func (l Lines) WithDCLO(on bool) Lines { return l.with(lineDCLO, on) }
func (l Lines) WithNPR(on bool) Lines  { return l.with(lineNPR, on) }
func (l Lines) WithNPG(on bool) Lines  { return l.with(lineNPG, on) }
func (l Lines) WithBBSY(on bool) Lines { return l.with(lineBBSY, on) }
func (l Lines) WithSACK(on bool) Lines { return l.with(lineSACK, on) }
func (l Lines) WithINTR(on bool) Lines { return l.with(lineINTR, on) }
func (l Lines) WithPA(on bool) Lines   { return l.with(linePA, on) }
func (l Lines) WithPB(on bool) Lines   { return l.with(linePB, on) }
func (l Lines) WithBR(level uint8, on bool) Lines {
	if level < 4 || level > 7 {
		return l
	}
	return l.with(uint64(lineBR4)<<uint(level-4), on)
}
func (l Lines) WithBG(level uint8, on bool) Lines {
	if level < 4 || level > 7 {
		return l
	}
	return l.with(uint64(lineBG4)<<uint(level-4), on)
}
func (l Lines) with(mask uint64, on bool) Lines {
	if on {
		return Lines(uint64(l) | mask)
	}
	return Lines(uint64(l) &^ mask)
}

// Packet is the fixed endpoint packet. Address and cycle are already resolved
// by the transport selector; the endpoint receives only the bus data plus a
// small response status. No tagged Aiki value is constructed.
type Packet realization.Word

const (
	packetDataMask Packet = 0xffff
	packetAck      Packet = 1 << 16
	packetFault    Packet = 1 << 17
)

func requestPacket(data uint16) realization.Word  { return realization.Word(data) }
func responsePacket(data uint16) realization.Word { return realization.Word(Packet(data) | packetAck) }
func faultPacket() realization.Word               { return realization.Word(packetFault) }
func packetData(packet realization.Word) uint16   { return uint16(Packet(packet) & packetDataMask) }
func packetAcked(packet realization.Word) bool    { return Packet(packet)&packetAck != 0 }
func packetFaulted(packet realization.Word) bool  { return Packet(packet)&packetFault != 0 }

// Status is the architectural result of one mechanically completed transfer.
type Status uint8

const (
	Complete Status = iota
	NoResponse
	Rejected
	Yield
)

// Result is intentionally a fixed Go struct. It is not the packet sent to the
// endpoint and is not boxed into Aiki during optimized composition.
type Result struct {
	Status   Status
	Data     uint16
	Endpoint realization.EndpointID
	Offset   uint32
}

// Registration owns the four operation-specific routes for one architectural
// endpoint range. It is control-plane state only and never appears in a transfer.
type Registration struct {
	IDs [4]realization.EndpointID
}

// Trace is populated only when a stepper/observer explicitly asks for physical
// transfer phases. Normal execution performs the same semantic operation and
// pays no trace allocation or historical delay.
type Trace struct {
	Count uint8
	Lines [4]Lines
}

// Counts are architectural transfer counts, not timing statistics.
type Counts struct {
	DATI, DATIP, DATO, DATOB, Timeouts uint64
}

// Bus is the optimized UNIBUS transaction realization. Topology dispatch is
// owned by Transport; this object owns only bus transaction state.
type Bus struct {
	transport   *realization.Transport
	lines       Lines
	pauseMaster MasterID
	pauseValid  bool
	counts      Counts
}

// NewBus creates a 20-bit selector space: two admitted cycle bits followed by
// the 18-bit UNIBUS address. The miss endpoint encodes no response immediately.
func NewBus() (*Bus, error) {
	t, err := realization.NewTransport(20, func(offset uint32, packet realization.Word) realization.Word {
		return 0 // neither ACK nor FAULT => no slave response
	})
	if err != nil {
		return nil, err
	}
	return &Bus{transport: t}, nil
}

func selector(c Cycle, address uint32) uint32 {
	return uint32(c&3)<<addressBits | (address & addressMask)
}

func (b *Bus) Lines() Lines                  { return b.lines }
func (b *Bus) Counts() Counts                { return b.counts }
func (b *Bus) PauseMaster() (MasterID, bool) { return b.pauseMaster, b.pauseValid }

// BusState is the rollback-safe operational state of the optimized bus.
// Topology is composition state and is deliberately not part of a CPU batch
// transaction.
type BusState struct {
	Lines       Lines
	PauseMaster MasterID
	PauseValid  bool
	Counts      Counts
}

func (b *Bus) Snapshot() BusState {
	return BusState{Lines: b.lines, PauseMaster: b.pauseMaster, PauseValid: b.pauseValid, Counts: b.counts}
}

func (b *Bus) Restore(s BusState) {
	b.lines, b.pauseMaster, b.pauseValid, b.counts = s.Lines, s.PauseMaster, s.PauseValid, s.Counts
}

// registerCycle admits one operation-specific endpoint range. Because cycle is
// part of the selector, the endpoint function itself does not branch on cycle.
func (b *Bus) registerCycle(c Cycle, low, high uint32, endpoint realization.DirectEndpoint) (realization.EndpointID, error) {
	return b.transport.RegisterDirect(selector(c, low), selector(c, high), endpoint)
}

// RegisterInterpreted admits the same address range for every transfer type.
// It is primarily a generality boundary for later cuts; no Aiki evaluator call
// occurs inside Cycle. Instead Cycle returns Yield with resolved endpoint/offset.
func (b *Bus) RegisterInterpreted(low, high uint32) (Registration, error) {
	var reg Registration
	for c := DATI; c <= DATOB; c++ {
		id, err := b.transport.RegisterInterpreted(selector(c, low), selector(c, high))
		if err != nil {
			for i := 0; i < int(c); i++ {
				_ = b.transport.Unregister(reg.IDs[i])
			}
			return Registration{}, err
		}
		reg.IDs[c] = id
	}
	return reg, nil
}

// Unregister removes a previously admitted endpoint. Dispatch returns to the
// miss realization immediately; no transfer-time topology branch is added.
func (b *Bus) Unregister(reg Registration) error {
	for _, id := range reg.IDs {
		if id == 0 {
			continue
		}
		if err := b.transport.Unregister(id); err != nil {
			return err
		}
	}
	return nil
}

func (b *Bus) SetINIT(on bool) { b.lines = b.lines.WithINIT(on) }
func (b *Bus) SetACLO(on bool) { b.lines = b.lines.WithACLO(on) }
func (b *Bus) SetDCLO(on bool) { b.lines = b.lines.WithDCLO(on) }

// Cycle performs one architectural UNIBUS transfer with no artificial delay.
func (b *Bus) Cycle(master MasterID, cycle Cycle, address uint32, data uint16) Result {
	return b.cycle(master, cycle, address, data, nil)
}

// CycleTrace performs the same operation and additionally projects the physical
// handshake line sequence for an explicit stepper/observer request.
func (b *Bus) CycleTrace(master MasterID, cycle Cycle, address uint32, data uint16, trace *Trace) Result {
	if trace != nil {
		*trace = Trace{}
	}
	return b.cycle(master, cycle, address, data, trace)
}

func (b *Bus) cycle(master MasterID, cycle Cycle, address uint32, data uint16, trace *Trace) Result {
	if master == 0 || address > addressMask || cycle > DATOB {
		return Result{Status: Rejected}
	}
	if b.pauseValid && (master != b.pauseMaster || (cycle != DATO && cycle != DATOB)) {
		return Result{Status: Rejected}
	}

	asserted := TransferLines(b.lines, cycle, address, data, true, false)
	b.trace(trace, asserted)
	// Reference semantics count the transfer when the master asserts it, not
	// only after SSYN. A no-response cycle therefore increments both its cycle
	// count and the timeout count.
	switch cycle {
	case DATI:
		b.counts.DATI++
	case DATIP:
		b.counts.DATIP++
	case DATO:
		b.counts.DATO++
	case DATOB:
		b.counts.DATOB++
	}
	out := b.transport.Transfer(selector(cycle, address), requestPacket(data))
	if out.Yield {
		// No component state has been advanced. The caller may run the interpreted
		// endpoint and resume via CompleteYield in a later cut.
		return Result{Status: Yield, Endpoint: out.Endpoint, Offset: out.Offset, Data: data}
	}
	if packetFaulted(out.Packet) {
		return Result{Status: Rejected, Endpoint: out.Endpoint, Offset: out.Offset}
	}
	if !packetAcked(out.Packet) {
		b.counts.Timeouts++
		b.trace(trace, b.lines)
		return Result{Status: NoResponse, Endpoint: out.Endpoint, Offset: out.Offset}
	}

	responseData := packetData(out.Packet)
	busData := data
	if cycle == DATI || cycle == DATIP {
		busData = responseData
	}
	ack := TransferLines(b.lines, cycle, address, busData, true, true)
	b.trace(trace, ack)
	b.trace(trace, TransferLines(b.lines, cycle, address, busData, false, true))

	switch cycle {
	case DATIP:
		b.pauseMaster, b.pauseValid = master, true
	case DATO, DATOB:
		if b.pauseValid {
			b.pauseMaster, b.pauseValid = 0, false
		}
	}
	b.trace(trace, b.lines)
	return Result{Status: Complete, Data: busData, Endpoint: out.Endpoint, Offset: out.Offset}
}

func (b *Bus) trace(trace *Trace, lines Lines) {
	if trace == nil || trace.Count >= uint8(len(trace.Lines)) {
		return
	}
	trace.Lines[trace.Count] = lines
	trace.Count++
}

// CompleteExternal applies the architectural bus-side completion of a transfer
// whose endpoint was executed outside the optimized realization. It is used
// only at an interpreted endpoint boundary. The normal direct endpoint path
// remains Cycle -> direct binding -> completion with no extra call boundary.
func (b *Bus) CompleteExternal(master MasterID, cycle Cycle, address uint32, data uint16, response uint16, ack bool) Result {
	if master == 0 || address > addressMask || cycle > DATOB {
		return Result{Status: Rejected}
	}
	if b.pauseValid && (master != b.pauseMaster || (cycle != DATO && cycle != DATOB)) {
		return Result{Status: Rejected}
	}
	switch cycle {
	case DATI:
		b.counts.DATI++
	case DATIP:
		b.counts.DATIP++
	case DATO:
		b.counts.DATO++
	case DATOB:
		b.counts.DATOB++
	}
	if !ack {
		b.counts.Timeouts++
		return Result{Status: NoResponse}
	}
	busData := data
	if cycle == DATI || cycle == DATIP {
		busData = response
	}
	// Running mode retains only the stable line image. Explicit CycleTrace is
	// the surface that materializes intermediate MSYN/SSYN phases.
	b.lines = TransferLines(b.lines, cycle, address, busData, false, false)
	switch cycle {
	case DATIP:
		b.pauseMaster, b.pauseValid = master, true
	case DATO, DATOB:
		if b.pauseValid {
			b.pauseMaster, b.pauseValid = 0, false
		}
	}
	return Result{Status: Complete, Data: busData}
}
