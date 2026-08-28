package substrate

import (
	"aiki/engine/runtime/hal"
	pdp11 "aiki/engine/runtime/realization/pdp11"
	"aiki/engine/semantics/value"
	"math/big"
	"sync"
)

const pdp11Provider = "pdp11/005"

type pdp11BusBinding struct {
	bus         *pdp11.Bus
	core        *pdp11.CoreMemory
	interpreted []pdp11.Registration
}

type pdp11CPUInstance struct {
	cpu   *pdp11.CPU
	busID uint32
}

var pdp11Registry = struct {
	sync.Mutex
	next  uint32
	buses map[uint32]*pdp11BusBinding
	cores map[uint32]*pdp11.CoreMemory
	cpus  map[uint32]*pdp11CPUInstance
	tmNPR map[uint32]*pdp11.TMNPR
	rkNPR map[uint32]*pdp11.RKNPR
}{
	next:  1,
	buses: map[uint32]*pdp11BusBinding{},
	cores: map[uint32]*pdp11.CoreMemory{},
	cpus:  map[uint32]*pdp11CPUInstance{},
	tmNPR: map[uint32]*pdp11.TMNPR{},
	rkNPR: map[uint32]*pdp11.RKNPR{},
}

func pdp11Opaque(kind string, id uint32) value.Value {
	return &value.Opaque{Provider: pdp11Provider, Kind: kind, Bits: id}
}

func pdp11Handle(v value.Value, kind, name string) (uint32, value.Value) {
	o, ok := v.(*value.Opaque)
	if !ok || o.Provider != pdp11Provider || o.Kind != kind || o.Bits == 0 {
		return 0, value.NewFault("%s: expected pdp11/005 %s handle", name, kind)
	}
	return o.Bits, nil
}

func pdp11Uint(v value.Value, name string, max uint64) (uint64, value.Value) {
	var x uint64
	switch n := v.(type) {
	case *value.Number:
		if !n.IsInt() || n.Sign() < 0 || !n.IsUint64() {
			return 0, value.NewFault("%s: expected non-negative integer", name)
		}
		x = n.Uint64Value()
	case *value.Opaque:
		if n.Provider != "machine/ffi" || (n.Kind != "byte" && n.Kind != "word" && n.Kind != "addr18") {
			return 0, value.NewFault("%s: expected non-negative integer or machine scalar", name)
		}
		x = uint64(n.Bits)
	default:
		return 0, value.NewFault("%s: expected non-negative integer or machine scalar", name)
	}
	if x > max {
		return 0, value.NewFault("%s: integer out of range", name)
	}
	return x, nil
}

func pdp11Number(v uint64) value.Value {
	return value.NewNumberFromBigInt(new(big.Int).SetUint64(v))
}
func pdp11Signed(v int64) value.Value { return value.NewNumber(v, 1) }

func pdp11Int(v value.Value, name string, min, max int64) (int64, value.Value) {
	n, ok := v.(*value.Number)
	if !ok || !n.IsInt() || !n.IsInt64() {
		return 0, value.NewFault("%s: expected integer", name)
	}
	x := n.Int64Value()
	if x < min || x > max {
		return 0, value.NewFault("%s: integer out of range", name)
	}
	return x, nil
}

func pdp11WordList(v value.Value, name string) ([8]uint16, value.Value) {
	var out [8]uint16
	l, ok := v.(*value.List)
	if !ok || len(l.Elements) != 8 {
		return out, value.NewFault("%s: expected 8-word list", name)
	}
	for i, e := range l.Elements {
		x, f := pdp11Uint(e, name, 0xffff)
		if f != nil {
			return out, f
		}
		out[i] = uint16(x)
	}
	return out, nil
}

func pdp11ModeSymbol(v value.Value, name string) (pdp11.Mode, value.Value) {
	s, ok := v.(*value.Symbol)
	if !ok {
		return 0, value.NewFault("%s: expected mode symbol", name)
	}
	switch s.Val {
	case "kernel":
		return pdp11.ModeKernel, nil
	case "user":
		return pdp11.ModeUser, nil
	default:
		return pdp11.ModeIllegal, nil
	}
}

func pdp11AccessSymbol(v value.Value, name string) (pdp11.Access, value.Value) {
	s, ok := v.(*value.Symbol)
	if !ok {
		return 0, value.NewFault("%s: expected access symbol", name)
	}
	switch s.Val {
	case "fetch":
		return pdp11.AccessFetch, nil
	case "read":
		return pdp11.AccessRead, nil
	case "modify":
		return pdp11.AccessModify, nil
	case "write":
		return pdp11.AccessWrite, nil
	case "none":
		return pdp11.AccessRead, nil
	default:
		return 0, value.NewFault("%s: unknown access symbol", name)
	}
}

func pdp11KTState(v value.Value, name string) (pdp11.KT11State, value.Value) {
	var out pdp11.KT11State
	l, ok := v.(*value.List)
	if !ok || l.Shape != "kt11d_status" || len(l.Elements) != 16 {
		return out, value.NewFault("%s: expected kt11d_status", name)
	}
	u16 := func(i int) (uint16, value.Value) { x, f := pdp11Uint(l.Elements[i], name, 0xffff); return uint16(x), f }
	u32 := func(i int) (uint32, value.Value) {
		x, f := pdp11Uint(l.Elements[i], name, 0x3ffff)
		return uint32(x), f
	}
	u64 := func(i int) (uint64, value.Value) { return pdp11Uint(l.Elements[i], name, ^uint64(0)) }
	var f value.Value
	if out.SR0, f = u16(0); f != nil {
		return out, f
	}
	if out.SR2, f = u16(1); f != nil {
		return out, f
	}
	b, ok := l.Elements[3].(*value.Boolean)
	if !ok {
		return out, value.NewFault("%s: expected frozen boolean", name)
	}
	out.Frozen = b.Val
	if out.LastVA, f = u16(4); f != nil {
		return out, f
	}
	if out.LastPA, f = u32(5); f != nil {
		return out, f
	}
	if out.LastAccess, f = pdp11AccessSymbol(l.Elements[6], name); f != nil {
		return out, f
	}
	if out.LastMode, f = pdp11ModeSymbol(l.Elements[7], name); f != nil {
		return out, f
	}
	if out.Translations, f = u64(8); f != nil {
		return out, f
	}
	if out.Aborts, f = u64(9); f != nil {
		return out, f
	}
	if out.KPAR, f = pdp11WordList(l.Elements[10], name); f != nil {
		return out, f
	}
	if out.KPDR, f = pdp11WordList(l.Elements[11], name); f != nil {
		return out, f
	}
	if out.UPAR, f = pdp11WordList(l.Elements[12], name); f != nil {
		return out, f
	}
	if out.UPDR, f = pdp11WordList(l.Elements[13], name); f != nil {
		return out, f
	}
	if out.KSP, f = u16(14); f != nil {
		return out, f
	}
	if out.USP, f = u16(15); f != nil {
		return out, f
	}
	return out, nil
}

func pdp11WordListValue(words [8]uint16) value.Value {
	elems := make([]value.Value, 8)
	for i, w := range words {
		elems[i] = pdp11Number(uint64(w))
	}
	return &value.List{Elements: elems}
}

func pdp11AccessValue(a pdp11.Access) value.Value {
	s := "read"
	switch a {
	case pdp11.AccessFetch:
		s = "fetch"
	case pdp11.AccessModify:
		s = "modify"
	case pdp11.AccessWrite:
		s = "write"
	}
	return &value.Symbol{Val: s}
}
func pdp11ModeValue(m pdp11.Mode) value.Value {
	s := "illegal"
	if m == pdp11.ModeKernel {
		s = "kernel"
	}
	if m == pdp11.ModeUser {
		s = "user"
	}
	return &value.Symbol{Val: s}
}

func pdp11KTStatusValue(s pdp11.KT11State) value.Value {
	return &value.List{Shape: "kt11d_status", Elements: []value.Value{
		pdp11Number(uint64(s.SR0)), pdp11Number(uint64(s.SR2)), &value.Boolean{Val: s.SR0&1 != 0}, &value.Boolean{Val: s.Frozen},
		pdp11Number(uint64(s.LastVA)), pdp11Number(uint64(s.LastPA)), pdp11AccessValue(s.LastAccess), pdp11ModeValue(s.LastMode),
		pdp11Number(s.Translations), pdp11Number(s.Aborts), pdp11WordListValue(s.KPAR), pdp11WordListValue(s.KPDR),
		pdp11WordListValue(s.UPAR), pdp11WordListValue(s.UPDR), pdp11Number(uint64(s.KSP)), pdp11Number(uint64(s.USP)),
	}}
}

func halPDP11BusNew(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.bus_new"
	if len(args) != 0 {
		return value.NewFault("%s: want 0 arguments", name)
	}
	bus, err := pdp11.NewBus()
	if err != nil {
		return value.NewFault("%s: %v", name, err)
	}
	pdp11Registry.Lock()
	id := pdp11Registry.next
	pdp11Registry.next++
	pdp11Registry.buses[id] = &pdp11BusBinding{bus: bus}
	pdp11Registry.Unlock()
	return pdp11Opaque("bus", id)
}

func halPDP11CoreNew(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.core_new"
	if len(args) != 1 {
		return value.NewFault("%s: want 1 argument", name)
	}
	store, ok := args[0].(*value.FixedStore)
	if !ok {
		return value.NewFault("%s: expected word store/ffi backing", name)
	}
	core, err := pdp11.NewCoreMemoryFixed(store)
	if err != nil {
		return value.NewFault("%s: %v", name, err)
	}
	pdp11Registry.Lock()
	id := pdp11Registry.next
	pdp11Registry.next++
	pdp11Registry.cores[id] = core
	pdp11Registry.Unlock()
	return pdp11Opaque("core", id)
}

func halPDP11BusAttachCore(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.bus_attach_core"
	if len(args) != 3 {
		return value.NewFault("%s: want 3 arguments", name)
	}
	busID, f := pdp11Handle(args[0], "bus", name)
	if f != nil {
		return f
	}
	coreID, f := pdp11Handle(args[1], "core", name)
	if f != nil {
		return f
	}
	low, f := pdp11Uint(args[2], name, 0x3ffff)
	if f != nil {
		return f
	}
	pdp11Registry.Lock()
	binding := pdp11Registry.buses[busID]
	core := pdp11Registry.cores[coreID]
	pdp11Registry.Unlock()
	if binding == nil || core == nil {
		return value.NewFault("%s: stale realization handle", name)
	}
	if binding.core != nil {
		return value.NewFault("%s: core endpoint already attached", name)
	}
	if _, err := core.Register(binding.bus, uint32(low)); err != nil {
		return value.NewFault("%s: %v", name, err)
	}
	binding.core = core
	return value.TRUE
}

func halPDP11CPUNew(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.cpu_new"
	if len(args) != 2 {
		return value.NewFault("%s: want 2 arguments", name)
	}
	regs, ok := args[0].(*value.FixedStore)
	if !ok {
		return value.NewFault("%s: expected register store/ffi", name)
	}
	busID, f := pdp11Handle(args[1], "bus", name)
	if f != nil {
		return f
	}
	pdp11Registry.Lock()
	binding := pdp11Registry.buses[busID]
	pdp11Registry.Unlock()
	if binding == nil || binding.core == nil {
		return value.NewFault("%s: bus has no admitted core endpoint", name)
	}
	cpu, err := pdp11.NewCPU(regs, binding.bus, binding.core, nil)
	if err != nil {
		return value.NewFault("%s: %v", name, err)
	}
	pdp11Registry.Lock()
	id := pdp11Registry.next
	pdp11Registry.next++
	pdp11Registry.cpus[id] = &pdp11CPUInstance{cpu: cpu, busID: busID}
	pdp11Registry.Unlock()
	return pdp11Opaque("cpu", id)
}

func halPDP11CPUSyncControl(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.cpu_sync_control"
	if len(args) != 2 {
		return value.NewFault("%s: want 2 arguments", name)
	}
	id, f := pdp11Handle(args[0], "cpu", name)
	if f != nil {
		return f
	}
	status, ok := args[1].(*value.List)
	if !ok || status.Shape != "kd11a_cpu_status" || len(status.Elements) != 14 {
		return value.NewFault("%s: expected kd11a_cpu_status", name)
	}
	mode, ok := status.Elements[1].(*value.Symbol)
	if !ok {
		return value.NewFault("%s: expected CPU mode", name)
	}
	level, f := pdp11Int(status.Elements[9], name, -1, 7)
	if f != nil {
		return f
	}
	vector, f := pdp11Uint(status.Elements[10], name, 0xffff)
	if f != nil {
		return f
	}
	power, ok := status.Elements[11].(*value.Symbol)
	if !ok {
		return value.NewFault("%s: expected power event", name)
	}
	pdp11Registry.Lock()
	entry := pdp11Registry.cpus[id]
	pdp11Registry.Unlock()
	if entry == nil {
		return value.NewFault("%s: stale realization handle", name)
	}
	switch mode.Val {
	case "running":
		entry.cpu.SetMode(pdp11.CPUComplete)
	case "waiting":
		entry.cpu.SetMode(pdp11.CPUWait)
	case "halted":
		entry.cpu.SetMode(pdp11.CPUHalt)
	case "fatal":
		entry.cpu.SetMode(pdp11.CPUFatal)
	default:
		return value.NewFault("%s: unsupported CPU mode", name)
	}
	entry.cpu.SetInterrupt(int8(level), uint16(vector))
	entry.cpu.SetPowerPending(power.Val != "none")
	return value.TRUE
}

func pdp11CPURunValue(cpu *pdp11.CPU, r pdp11.CPURunResult) value.Value {
	return &value.List{Shape: "pdp11_cpu_run", Elements: []value.Value{
		pdp11Number(uint64(r.Completed)),
		pdp11Number(uint64(r.Status)),
		newWord(uint32(r.PC)),
		newWord(uint32(r.IR)),
		pdp11Number(r.ModeledNS),
		pdp11Number(uint64(r.TrapVector)),
		pdp11Number(uint64(r.External.Cycle)),
		pdp11Number(uint64(r.External.Address)),
		pdp11Number(uint64(r.External.Data)),
		pdp11Number(uint64(r.External.Endpoint)),
		pdp11Number(uint64(r.External.Offset)),
		func() value.Value { level, _ := cpu.PendingInterrupt(); return pdp11Signed(int64(level)) }(),
		func() value.Value { _, vector := cpu.PendingInterrupt(); return pdp11Number(uint64(vector)) }(),
		&value.Boolean{Val: cpu.PowerPending()},
	}}
}

func halPDP11BusAttachInterpreted(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.bus_attach_interpreted"
	if len(args) != 3 {
		return value.NewFault("%s: want 3 arguments", name)
	}
	busID, f := pdp11Handle(args[0], "bus", name)
	if f != nil {
		return f
	}
	low, f := pdp11Uint(args[1], name, 0x3ffff)
	if f != nil {
		return f
	}
	high, f := pdp11Uint(args[2], name, 0x3ffff)
	if f != nil {
		return f
	}
	if high < low {
		return value.NewFault("%s: high address precedes low", name)
	}
	pdp11Registry.Lock()
	binding := pdp11Registry.buses[busID]
	pdp11Registry.Unlock()
	if binding == nil {
		return value.NewFault("%s: stale realization handle", name)
	}
	reg, err := binding.bus.RegisterInterpreted(uint32(low), uint32(high))
	if err != nil {
		return value.NewFault("%s: %v", name, err)
	}
	binding.interpreted = append(binding.interpreted, reg)
	return value.TRUE
}

func halPDP11CPURun(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.cpu_run"
	if len(args) != 2 {
		return value.NewFault("%s: want 2 arguments", name)
	}
	id, f := pdp11Handle(args[0], "cpu", name)
	if f != nil {
		return f
	}
	limit, f := pdp11Uint(args[1], name, 1<<32-1)
	if f != nil {
		return f
	}
	pdp11Registry.Lock()
	entry := pdp11Registry.cpus[id]
	pdp11Registry.Unlock()
	if entry == nil {
		return value.NewFault("%s: stale realization handle", name)
	}
	r := entry.cpu.Run(uint32(limit))
	return pdp11CPURunValue(entry.cpu, r)
}

func halPDP11CPUResume(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.cpu_resume"
	if len(args) != 3 {
		return value.NewFault("%s: want 3 arguments", name)
	}
	id, f := pdp11Handle(args[0], "cpu", name)
	if f != nil {
		return f
	}
	data, f := pdp11Uint(args[1], name, 0xffff)
	if f != nil {
		return f
	}
	ack, ok := args[2].(*value.Boolean)
	if !ok {
		return value.NewFault("%s: expected ack boolean", name)
	}
	pdp11Registry.Lock()
	entry := pdp11Registry.cpus[id]
	pdp11Registry.Unlock()
	if entry == nil {
		return value.NewFault("%s: stale realization handle", name)
	}
	r := entry.cpu.Resume(uint16(data), ack.Val)
	return pdp11CPURunValue(entry.cpu, pdp11.CPURunResult{
		Completed: func() uint32 {
			if r.Status == pdp11.CPUYield {
				return 0
			}
			return 1
		}(),
		Status: r.Status, PC: r.PC, IR: r.IR, TrapVector: r.TrapVector, ModeledNS: uint64(r.ModeledNS), External: r.External,
	})
}

func pdp11CycleSymbol(v value.Value, name string, allowNone bool) (pdp11.Cycle, bool, value.Value) {
	s, ok := v.(*value.Symbol)
	if !ok {
		return 0, false, value.NewFault("%s: expected cycle symbol", name)
	}
	switch s.Val {
	case "dati":
		return pdp11.DATI, true, nil
	case "datip":
		return pdp11.DATIP, true, nil
	case "dato":
		return pdp11.DATO, true, nil
	case "datob":
		return pdp11.DATOB, true, nil
	case "none":
		if allowNone {
			return 0, false, nil
		}
	}
	return 0, false, value.NewFault("%s: invalid cycle symbol", name)
}

func halPDP11BusSyncState(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.bus_sync_state"
	if len(args) != 2 {
		return value.NewFault("%s: want 2 arguments", name)
	}
	id, f := pdp11Handle(args[0], "bus", name)
	if f != nil {
		return f
	}
	status, ok := args[1].(*value.List)
	if !ok || status.Shape != "unibus_status" || len(status.Elements) < 18 {
		return value.NewFault("%s: expected unibus status", name)
	}
	phase, ok := status.Elements[0].(*value.Symbol)
	if !ok || phase.Val != "idle" {
		return value.NewFault("%s: reference UNIBUS must be idle at realization boundary", name)
	}
	pause, ok := status.Elements[7].(*value.Symbol)
	if !ok {
		return value.NewFault("%s: invalid pause master", name)
	}
	counts, ok := status.Elements[8].(*value.List)
	if !ok || counts.Shape != "unibus_counts" || len(counts.Elements) != 5 {
		return value.NewFault("%s: invalid UNIBUS counts", name)
	}
	var c [5]uint64
	for i := range c {
		x, fault := pdp11Uint(counts.Elements[i], name, ^uint64(0))
		if fault != nil {
			return fault
		}
		c[i] = x
	}
	init, ok := status.Elements[14].(*value.Boolean)
	if !ok {
		return value.NewFault("%s: invalid INIT state", name)
	}
	aclo, ok := status.Elements[15].(*value.Boolean)
	if !ok {
		return value.NewFault("%s: invalid AC LO state", name)
	}
	dclo, ok := status.Elements[16].(*value.Boolean)
	if !ok {
		return value.NewFault("%s: invalid DC LO state", name)
	}
	pdp11Registry.Lock()
	binding := pdp11Registry.buses[id]
	pdp11Registry.Unlock()
	if binding == nil {
		return value.NewFault("%s: stale realization handle", name)
	}
	state := binding.bus.Snapshot()
	state.Lines = 0
	state.Lines = state.Lines.WithINIT(init.Val).WithACLO(aclo.Val).WithDCLO(dclo.Val)
	state.PauseMaster, state.PauseValid = 0, false
	if pause.Val != "none" {
		state.PauseValid = true
		if pause.Val == "kd11_a" {
			state.PauseMaster = 1
		} else {
			// Preserve the fact that another master owns the DATIP obligation.
			state.PauseMaster = 2
		}
	}
	state.Counts = pdp11.Counts{DATI: c[0], DATIP: c[1], DATO: c[2], DATOB: c[3], Timeouts: c[4]}
	binding.bus.Restore(state)
	return value.TRUE
}

func halPDP11CoreSyncState(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.core_sync_state"
	if len(args) != 2 {
		return value.NewFault("%s: want 2 arguments", name)
	}
	id, f := pdp11Handle(args[0], "core", name)
	if f != nil {
		return f
	}
	status, ok := args[1].(*value.List)
	if !ok || status.Shape != "core_memory_status" || len(status.Elements) != 8 {
		return value.NewFault("%s: expected core-memory status", name)
	}
	words, f := pdp11Uint(status.Elements[0], name, 126976)
	if f != nil {
		return f
	}
	phase, ok := status.Elements[2].(*value.Symbol)
	if !ok || (phase.Val != "idle" && phase.Val != "paused") {
		return value.NewFault("%s: invalid core-memory phase", name)
	}
	paused := phase.Val == "paused"
	var pauseAddr uint64
	if paused {
		pauseAddr, f = pdp11Uint(status.Elements[3], name, 0x3ffff)
		if f != nil {
			return f
		}
	}
	cycle, validCycle, f := pdp11CycleSymbol(status.Elements[4], name, true)
	if f != nil {
		return f
	}
	lastAddr, f := pdp11Uint(status.Elements[5], name, 0x3ffff)
	if f != nil {
		return f
	}
	lastData, f := pdp11Uint(status.Elements[6], name, 0xffff)
	if f != nil {
		return f
	}
	counts, ok := status.Elements[7].(*value.List)
	if !ok || counts.Shape != "core_memory_counts" || len(counts.Elements) != 3 {
		return value.NewFault("%s: invalid core-memory counts", name)
	}
	reads, f := pdp11Uint(counts.Elements[0], name, ^uint64(0))
	if f != nil {
		return f
	}
	writes, f := pdp11Uint(counts.Elements[1], name, ^uint64(0))
	if f != nil {
		return f
	}
	byteWrites, f := pdp11Uint(counts.Elements[2], name, ^uint64(0))
	if f != nil {
		return f
	}
	pdp11Registry.Lock()
	core := pdp11Registry.cores[id]
	pdp11Registry.Unlock()
	if core == nil {
		return value.NewFault("%s: stale realization handle", name)
	}
	current := core.State()
	if uint64(current.Words) != words {
		return value.NewFault("%s: memory size mismatch", name)
	}
	core.RestoreState(pdp11.CoreState{
		Words: uint32(words), Paused: paused, PauseAddr: uint32(pauseAddr),
		LastCycle: cycle, LastValid: validCycle, LastAddr: uint32(lastAddr), LastData: uint16(lastData),
		Reads: reads, Writes: writes, ByteWrites: byteWrites,
	})
	return value.TRUE
}

func halPDP11BusState(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.bus_state"
	if len(args) != 1 {
		return value.NewFault("%s: want 1 argument", name)
	}
	id, f := pdp11Handle(args[0], "bus", name)
	if f != nil {
		return f
	}
	pdp11Registry.Lock()
	binding := pdp11Registry.buses[id]
	pdp11Registry.Unlock()
	if binding == nil {
		return value.NewFault("%s: stale realization handle", name)
	}
	s := binding.bus.Snapshot()
	return &value.List{Shape: "pdp11_bus_state", Elements: []value.Value{
		pdp11Number(uint64(s.Lines)),
		pdp11Number(uint64(s.PauseMaster)),
		&value.Boolean{Val: s.PauseValid},
		pdp11Number(s.Counts.DATI),
		pdp11Number(s.Counts.DATIP),
		pdp11Number(s.Counts.DATO),
		pdp11Number(s.Counts.DATOB),
		pdp11Number(s.Counts.Timeouts),
	}}
}

func halPDP11CoreState(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.core_state"
	if len(args) != 1 {
		return value.NewFault("%s: want 1 argument", name)
	}
	id, f := pdp11Handle(args[0], "core", name)
	if f != nil {
		return f
	}
	pdp11Registry.Lock()
	core := pdp11Registry.cores[id]
	pdp11Registry.Unlock()
	if core == nil {
		return value.NewFault("%s: stale realization handle", name)
	}
	s := core.State()
	lastCycle := int64(-1)
	if s.LastValid {
		lastCycle = int64(s.LastCycle)
	}
	pauseAddr := int64(-1)
	if s.Paused {
		pauseAddr = int64(s.PauseAddr)
	}
	return &value.List{Shape: "pdp11_core_state", Elements: []value.Value{
		pdp11Number(uint64(s.Words)),
		&value.Boolean{Val: s.Paused},
		pdp11Signed(pauseAddr),
		pdp11Signed(lastCycle),
		pdp11Number(uint64(s.LastAddr)),
		pdp11Number(uint64(s.LastData)),
		pdp11Number(s.Reads),
		pdp11Number(s.Writes),
		pdp11Number(s.ByteWrites),
	}}
}

func halPDP11CPUSyncKT11(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.cpu_sync_kt11"
	if len(args) != 2 {
		return value.NewFault("%s: want 2 arguments", name)
	}
	id, f := pdp11Handle(args[0], "cpu", name)
	if f != nil {
		return f
	}
	state, f := pdp11KTState(args[1], name)
	if f != nil {
		return f
	}
	pdp11Registry.Lock()
	entry := pdp11Registry.cpus[id]
	pdp11Registry.Unlock()
	if entry == nil {
		return value.NewFault("%s: stale realization handle", name)
	}
	if entry.cpu.MMU() == nil {
		entry.cpu.SetMMU(pdp11.NewKT11(state))
	} else {
		entry.cpu.MMU().Restore(state)
	}
	return value.TRUE
}

func halPDP11CPUKT11State(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.cpu_kt11_state"
	if len(args) != 1 {
		return value.NewFault("%s: want 1 argument", name)
	}
	id, f := pdp11Handle(args[0], "cpu", name)
	if f != nil {
		return f
	}
	pdp11Registry.Lock()
	entry := pdp11Registry.cpus[id]
	pdp11Registry.Unlock()
	if entry == nil || entry.cpu.MMU() == nil {
		return value.NewFault("%s: cpu has no KT11-D realization", name)
	}
	return pdp11KTStatusValue(entry.cpu.MMU().State())
}

func halPDP11CPUClearKT11(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.cpu_clear_kt11"
	if len(args) != 1 {
		return value.NewFault("%s: want 1 argument", name)
	}
	id, f := pdp11Handle(args[0], "cpu", name)
	if f != nil {
		return f
	}
	pdp11Registry.Lock()
	entry := pdp11Registry.cpus[id]
	pdp11Registry.Unlock()
	if entry == nil {
		return value.NewFault("%s: stale realization handle", name)
	}
	entry.cpu.SetMMU(nil)
	return value.TRUE
}

func pdp11TMNPRValue(id uint32, r pdp11.TMNPRResult) value.Value {
	status := "rejected"
	switch r.Status {
	case pdp11.TMNPRComplete:
		status = "complete"
	case pdp11.TMNPRYield:
		status = "yield"
	case pdp11.TMNPRNXM:
		status = "nxm"
	}
	bytesOut := make([]byte, len(r.Bytes))
	copy(bytesOut, r.Bytes)
	return &value.List{Shape: "pdp11_tm_npr_run", Elements: []value.Value{
		pdp11Opaque("tm_npr", id),
		&value.Symbol{Val: status},
		pdp11Number(uint64(r.Transferred)),
		pdp11Number(uint64(r.Address)),
		newWord(uint32(r.BRC)),
		&value.Bytes{Val: bytesOut},
		pdp11Number(uint64(r.External.Cycle)),
		pdp11Number(uint64(r.External.Address)),
		pdp11Number(uint64(r.External.Data)),
		pdp11Number(uint64(r.External.Endpoint)),
		pdp11Number(uint64(r.External.Offset)),
	}}
}

func pdp11TMNPRStore(npr *pdp11.TMNPR) uint32 {
	pdp11Registry.Lock()
	id := pdp11Registry.next
	pdp11Registry.next++
	pdp11Registry.tmNPR[id] = npr
	pdp11Registry.Unlock()
	return id
}

func halPDP11TMNPRTapeToBus(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.tm_npr_tape_to_bus"
	if len(args) != 4 {
		return value.NewFault("%s: want 4 arguments", name)
	}
	busID, f := pdp11Handle(args[0], "bus", name)
	if f != nil {
		return f
	}
	address, f := pdp11Uint(args[1], name, 0x3ffff)
	if f != nil {
		return f
	}
	brc, f := pdp11Uint(args[2], name, 0xffff)
	if f != nil {
		return f
	}
	data, ok := args[3].(*value.Bytes)
	if !ok {
		return value.NewFault("%s: expected bytes", name)
	}
	pdp11Registry.Lock()
	binding := pdp11Registry.buses[busID]
	pdp11Registry.Unlock()
	if binding == nil {
		return value.NewFault("%s: stale realization handle", name)
	}
	npr := pdp11.NewTMNPRTapeToBus(binding.bus, uint32(address), uint16(brc), data.Val)
	id := pdp11TMNPRStore(npr)
	return pdp11TMNPRValue(id, npr.Run())
}

func halPDP11TMNPRBusToTape(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.tm_npr_bus_to_tape"
	if len(args) != 3 {
		return value.NewFault("%s: want 3 arguments", name)
	}
	busID, f := pdp11Handle(args[0], "bus", name)
	if f != nil {
		return f
	}
	address, f := pdp11Uint(args[1], name, 0x3ffff)
	if f != nil {
		return f
	}
	brc, f := pdp11Uint(args[2], name, 0xffff)
	if f != nil {
		return f
	}
	pdp11Registry.Lock()
	binding := pdp11Registry.buses[busID]
	pdp11Registry.Unlock()
	if binding == nil {
		return value.NewFault("%s: stale realization handle", name)
	}
	npr := pdp11.NewTMNPRBusToTape(binding.bus, uint32(address), uint16(brc))
	id := pdp11TMNPRStore(npr)
	return pdp11TMNPRValue(id, npr.Run())
}

func halPDP11TMNPRResume(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.tm_npr_resume"
	if len(args) != 3 {
		return value.NewFault("%s: want 3 arguments", name)
	}
	id, f := pdp11Handle(args[0], "tm_npr", name)
	if f != nil {
		return f
	}
	data, f := pdp11Uint(args[1], name, 0xffff)
	if f != nil {
		return f
	}
	ack, ok := args[2].(*value.Boolean)
	if !ok {
		return value.NewFault("%s: expected ack boolean", name)
	}
	pdp11Registry.Lock()
	npr := pdp11Registry.tmNPR[id]
	pdp11Registry.Unlock()
	if npr == nil {
		return value.NewFault("%s: stale realization handle", name)
	}
	r := npr.Resume(uint16(data), ack.Val)
	if r.Status != pdp11.TMNPRYield {
		pdp11Registry.Lock()
		delete(pdp11Registry.tmNPR, id)
		pdp11Registry.Unlock()
	}
	return pdp11TMNPRValue(id, r)
}

func pdp11RKNPRValue(id uint32, r pdp11.RKNPRResult) value.Value {
	status := "rejected"
	switch r.Status {
	case pdp11.RKNPRComplete:
		status = "complete"
	case pdp11.RKNPRYield:
		status = "yield"
	case pdp11.RKNPRNXM:
		status = "nxm"
	}
	bytesOut := make([]byte, len(r.Bytes))
	copy(bytesOut, r.Bytes)
	return &value.List{Shape: "pdp11_rk_npr_run", Elements: []value.Value{
		pdp11Opaque("rk_npr", id),
		&value.Symbol{Val: status},
		pdp11Number(uint64(r.Transferred)),
		pdp11Number(uint64(r.Address)),
		pdp11Number(uint64(r.WC)),
		&value.Bytes{Val: bytesOut},
		&value.Boolean{Val: r.Mismatch},
		pdp11Number(uint64(r.LastData)),
		pdp11Number(uint64(r.External.Cycle)),
		pdp11Number(uint64(r.External.Address)),
		pdp11Number(uint64(r.External.Data)),
		pdp11Number(uint64(r.External.Endpoint)),
		pdp11Number(uint64(r.External.Offset)),
	}}
}

func pdp11RKNPRStore(npr *pdp11.RKNPR) uint32 {
	pdp11Registry.Lock()
	id := pdp11Registry.next
	pdp11Registry.next++
	pdp11Registry.rkNPR[id] = npr
	pdp11Registry.Unlock()
	return id
}

func halPDP11RKNPRStart(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.rk_npr_start"
	if len(args) != 7 {
		return value.NewFault("%s: want 7 arguments", name)
	}
	busID, f := pdp11Handle(args[0], "bus", name)
	if f != nil {
		return f
	}
	modeSym, ok := args[1].(*value.Symbol)
	if !ok {
		return value.NewFault("%s: expected mode symbol", name)
	}
	var mode pdp11.RKNPRMode
	switch modeSym.Val {
	case "read":
		mode = pdp11.RKDiskToBus
	case "write":
		mode = pdp11.RKBusToDisk
	case "write_check":
		mode = pdp11.RKWriteCheck
	default:
		return value.NewFault("%s: unknown mode", name)
	}
	address, f := pdp11Uint(args[2], name, 0x3ffff)
	if f != nil {
		return f
	}
	wc, f := pdp11Uint(args[3], name, 0xffff)
	if f != nil {
		return f
	}
	inh, ok := args[4].(*value.Boolean)
	if !ok {
		return value.NewFault("%s: expected inhibit boolean", name)
	}
	data, ok := args[5].(*value.Bytes)
	if !ok {
		return value.NewFault("%s: expected sector bytes", name)
	}
	words, f := pdp11Uint(args[6], name, uint64(len(data.Val)/2))
	if f != nil {
		return f
	}
	pdp11Registry.Lock()
	binding := pdp11Registry.buses[busID]
	pdp11Registry.Unlock()
	if binding == nil {
		return value.NewFault("%s: stale realization handle", name)
	}
	npr := pdp11.NewRKNPR(binding.bus, mode, uint32(address), uint16(wc), inh.Val, data.Val, uint32(words))
	id := pdp11RKNPRStore(npr)
	return pdp11RKNPRValue(id, npr.Run())
}

func halPDP11RKNPRResume(args []value.Value, ctx *hal.EvalContext) value.Value {
	const name = "pdp11/005.rk_npr_resume"
	if len(args) != 3 {
		return value.NewFault("%s: want 3 arguments", name)
	}
	id, f := pdp11Handle(args[0], "rk_npr", name)
	if f != nil {
		return f
	}
	data, f := pdp11Uint(args[1], name, 0xffff)
	if f != nil {
		return f
	}
	ack, ok := args[2].(*value.Boolean)
	if !ok {
		return value.NewFault("%s: expected ack boolean", name)
	}
	pdp11Registry.Lock()
	npr := pdp11Registry.rkNPR[id]
	pdp11Registry.Unlock()
	if npr == nil {
		return value.NewFault("%s: stale realization handle", name)
	}
	r := npr.Resume(uint16(data), ack.Val)
	if r.Status != pdp11.RKNPRYield {
		pdp11Registry.Lock()
		delete(pdp11Registry.rkNPR, id)
		pdp11Registry.Unlock()
	}
	return pdp11RKNPRValue(id, r)
}
