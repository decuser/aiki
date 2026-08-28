package pdp11

import (
	"aiki/engine/runtime/realization"
	"aiki/engine/semantics/value"
	"fmt"
)

const coreUnitWords = 8192
const coreMaxWords = 126976

// CoreState is the exact compact architectural state carried by the reference
// core-memory state machine, expressed without tagged lists.
type CoreState struct {
	Words      uint32
	Paused     bool
	PauseAddr  uint32
	LastCycle  Cycle
	LastValid  bool
	LastAddr   uint32
	LastData   uint16
	Reads      uint64
	Writes     uint64
	ByteWrites uint64
}

// CoreMemory is an admitted realization over a typed uint16 backing slice. The
// caller may bind this slice directly to the provider-owned memory backing store;
// no Aiki values are involved in endpoint traffic.
type coreWrite struct {
	address uint32
	value   uint16
	byte    bool
}

type CoreMemory struct {
	words  []uint16
	state  CoreState
	txn    bool
	saved  CoreState
	writes []coreWrite
}

func NewCoreMemory(words []uint16) (*CoreMemory, error) {
	n := len(words)
	if n < coreUnitWords || n > coreMaxWords || n%coreUnitWords != 0 {
		return nil, fmt.Errorf("pdp11 core: memory size must be 8K-word units within PDP-11/40 physical capacity")
	}
	return &CoreMemory{words: words, state: CoreState{Words: uint32(n)}}, nil
}

// NewCoreMemoryFixed binds directly to the word slice owned by store/ffi. This
// is a composition-time bridge only: after admission, endpoint traffic uses the
// typed []uint16 backing directly and does not call store/ffi or box values.
func NewCoreMemoryFixed(store *value.FixedStore) (*CoreMemory, error) {
	if store == nil || store.Kind != "word" {
		return nil, fmt.Errorf("pdp11 core: expected word store/ffi backing")
	}
	return NewCoreMemory(store.Words)
}

func (m *CoreMemory) State() CoreState  { return m.state }
func (m *CoreMemory) Words() []uint16   { return m.words }
func (m *CoreMemory) StagedWrites() int { return len(m.writes) }

// BeginTransaction makes endpoint state and writes rollback-safe while every
// individual UNIBUS cycle still executes at normal architectural granularity.
func (m *CoreMemory) BeginTransaction() {
	if m.txn {
		return
	}
	m.txn = true
	m.saved = m.state
	m.writes = m.writes[:0]
}

func (m *CoreMemory) CommitTransaction() {
	for _, w := range m.writes {
		idx := w.address >> 1
		if !w.byte {
			m.words[idx] = w.value
			continue
		}
		cur := m.words[idx]
		if w.address&1 == 0 {
			m.words[idx] = (cur & 0xff00) | (w.value & 0x00ff)
		} else {
			m.words[idx] = (cur & 0x00ff) | (w.value & 0xff00)
		}
	}
	m.writes = m.writes[:0]
	m.txn = false
}

func (m *CoreMemory) DiscardTransaction() {
	if m.txn {
		m.state = m.saved
	}
	m.writes = m.writes[:0]
	m.txn = false
}

// Register installs four operation-specific bindings. The selector has already
// resolved cycle and global address, so each handler receives only a local byte
// offset and packed data.
func (m *CoreMemory) Register(bus *Bus, low uint32) (Registration, error) {
	var reg Registration
	high := low + uint32(len(m.words))*2 - 1
	if high > addressMask {
		return reg, fmt.Errorf("pdp11 core: address range exceeds UNIBUS")
	}
	handlers := [4]realization.DirectEndpoint{m.dati, m.datip, m.dato, m.datob}
	for c := DATI; c <= DATOB; c++ {
		id, err := bus.registerCycle(c, low, high, handlers[c])
		if err != nil {
			for i := 0; i < int(c); i++ {
				_ = bus.transport.Unregister(reg.IDs[i])
			}
			return Registration{}, err
		}
		reg.IDs[c] = id
	}
	return reg, nil
}

func (m *CoreMemory) current(offset uint32) (uint32, uint16, bool) {
	index := offset >> 1
	if index >= uint32(len(m.words)) {
		return 0, 0, false
	}
	word := m.words[index]
	for _, w := range m.writes {
		if w.address>>1 != index {
			continue
		}
		if !w.byte {
			word = w.value
			continue
		}
		if w.address&1 == 0 {
			word = (word & 0xff00) | (w.value & 0x00ff)
		} else {
			word = (word & 0x00ff) | (w.value & 0xff00)
		}
	}
	return index, word, true
}

func (m *CoreMemory) writeAllowed(offset uint32) bool {
	return !m.state.Paused || (offset&^1) == m.state.PauseAddr
}

func (m *CoreMemory) dati(offset uint32, packet realization.Word) realization.Word {
	_, current, ok := m.current(offset)
	if !ok || m.state.Paused {
		return faultPacket()
	}
	m.state.LastCycle, m.state.LastValid = DATI, true
	m.state.LastAddr, m.state.LastData = offset, current
	m.state.Reads++
	return responsePacket(current)
}

func (m *CoreMemory) datip(offset uint32, packet realization.Word) realization.Word {
	_, current, ok := m.current(offset)
	if !ok || m.state.Paused {
		return faultPacket()
	}
	m.state.Paused, m.state.PauseAddr = true, offset&^1
	m.state.LastCycle, m.state.LastValid = DATIP, true
	m.state.LastAddr, m.state.LastData = offset, current
	m.state.Reads++
	return responsePacket(current)
}

func (m *CoreMemory) dato(offset uint32, packet realization.Word) realization.Word {
	index, _, ok := m.current(offset)
	if !ok || !m.writeAllowed(offset) {
		return faultPacket()
	}
	data := packetData(packet)
	if m.txn {
		m.writes = append(m.writes, coreWrite{address: offset, value: data})
	} else {
		m.words[index] = data
	}
	m.state.Paused = false
	m.state.LastCycle, m.state.LastValid = DATO, true
	m.state.LastAddr, m.state.LastData = offset, data
	m.state.Writes++
	return responsePacket(0)
}

func (m *CoreMemory) datob(offset uint32, packet realization.Word) realization.Word {
	index, current, ok := m.current(offset)
	if !ok || !m.writeAllowed(offset) {
		return faultPacket()
	}
	busData := packetData(packet)
	var next uint16
	if offset&1 != 0 {
		// On odd DATOB, UNIBUS A00=1 places the byte on D15:08.
		next = (current & 0x00ff) | (busData & 0xff00)
	} else {
		next = (current & 0xff00) | (busData & 0x00ff)
	}
	if m.txn {
		m.writes = append(m.writes, coreWrite{address: offset, value: busData, byte: true})
	} else {
		m.words[index] = next
	}
	m.state.Paused = false
	m.state.LastCycle, m.state.LastValid = DATOB, true
	m.state.LastAddr, m.state.LastData = offset, next
	m.state.Writes++
	m.state.ByteWrites++
	return responsePacket(0)
}

// RestoreState restores only compact endpoint state. The CPU interpreted-yield
// bridge uses this after a read-only prefix of an instruction. It must not be
// used to undo committed backing-memory writes.
func (m *CoreMemory) RestoreState(s CoreState) { m.state = s }
