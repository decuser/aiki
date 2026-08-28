package pdp11

import (
	"aiki/engine/semantics/value"
	"fmt"
)

const (
	cpuR0 = iota
	cpuR1
	cpuR2
	cpuR3
	cpuR4
	cpuR5
	cpuSP
	cpuPC
	cpuPSW
	cpuIR
	cpuRegisterWords
)

const (
	pswN uint16 = 0010
	pswZ uint16 = 0004
	pswV uint16 = 0002
	pswC uint16 = 0001
)

type CPUStatus uint8

const (
	CPUComplete CPUStatus = iota
	CPUHalt
	CPUWait
	CPUYield
	CPUFatal
	// CPUUnsupported is retained temporarily only so the Cut-3 provider ABI can
	// reject stale clients explicitly while they are migrated. The CPU never
	// returns it: every opcode now executes or takes an architectural trap.
	CPUUnsupported
)

type CPUResult struct {
	Status     CPUStatus
	PC         uint16
	IR         uint16
	TrapVector uint16
	ModeledNS  uint32
	External   ExternalRequest
}

// CPU is the combined KD11-A + UNIBUS realization. The Aiki KD11-A and UNIBUS
// state machines remain the semantic/parity authorities, but legal production
// instructions do not leave this realization for an interpreted fallback.
type ExternalRequest struct {
	Cycle    Cycle
	Address  uint32
	Data     uint16
	Endpoint uint32
	Offset   uint32
}

type externalCompletion struct {
	Request ExternalRequest
	Data    uint16
	Ack     bool
}

type CPU struct {
	regs            *value.FixedStore
	bus             *Bus
	core            *CoreMemory
	mmu             *KT11
	work            [cpuRegisterWords]uint16
	pending         *ExternalRequest
	replay          []externalCompletion
	replayCursor    int
	mode            CPUStatus
	irqLevel        int8
	irqVector       uint16
	powerPending    bool
	timingEISSource uint16
	timingEISValid  bool
}

func NewCPUCore(regs, memory *value.FixedStore) (*CPU, error) {
	return NewCPUCoreManaged(regs, memory, nil)
}

func NewCPUCoreManaged(regs, memory *value.FixedStore, mmu *KT11) (*CPU, error) {
	core, err := NewCoreMemoryFixed(memory)
	if err != nil {
		return nil, err
	}
	bus, err := NewBus()
	if err != nil {
		return nil, err
	}
	if _, err := core.Register(bus, 0); err != nil {
		return nil, err
	}
	return NewCPU(regs, bus, core, mmu)
}

func NewCPU(regs *value.FixedStore, bus *Bus, core *CoreMemory, mmu *KT11) (*CPU, error) {
	if regs == nil || regs.Kind != "word" || len(regs.Words) < cpuRegisterWords {
		return nil, fmt.Errorf("pdp11 cpu: expected 10-word register store")
	}
	if bus == nil || core == nil {
		return nil, fmt.Errorf("pdp11 cpu: bus and core realization are required")
	}
	return &CPU{regs: regs, bus: bus, core: core, mmu: mmu, mode: CPUComplete, irqLevel: -1}, nil
}

func (c *CPU) Bus() *Bus              { return c.bus }
func (c *CPU) Core() *CoreMemory      { return c.core }
func (c *CPU) MMU() *KT11             { return c.mmu }
func (c *CPU) SetMMU(mmu *KT11)       { c.mmu = mmu }
func (c *CPU) Mode() CPUStatus        { return c.mode }
func (c *CPU) SetMode(mode CPUStatus) { c.mode = mode }

func (c *CPU) SetInterrupt(level int8, vector uint16) {
	if level < 0 {
		c.irqLevel, c.irqVector = -1, 0
		return
	}
	if level > c.irqLevel {
		c.irqLevel, c.irqVector = level, vector
	}
}
func (c *CPU) PendingInterrupt() (int8, uint16) { return c.irqLevel, c.irqVector }
func (c *CPU) SetPowerPending(on bool)          { c.powerPending = on }
func (c *CPU) PowerPending() bool               { return c.powerPending }

func (c *CPU) interruptEligible(psw uint16) bool {
	if c.irqLevel < 0 {
		return false
	}
	return int(c.irqLevel) > int((psw>>5)&7)
}

func barePhysical(va uint16) uint32 {
	if va >= 0160000 {
		return uint32(va) + 0600000
	}
	return uint32(va)
}

// Step executes exactly one architectural instruction boundary. A legal opcode
// never yields to an interpreted CPU. Faults and reserved encodings enter their
// architectural vectors inside this realization. There is no multi-instruction
// transaction and no ordinary-instruction rollback.
func (c *CPU) Step() CPUResult {
	copy(c.work[:], c.regs.Words[:cpuRegisterWords])
	c.pending = nil
	c.replayCursor = 0
	startPC := c.work[cpuPC]
	startPSW := c.work[cpuPSW]
	if c.mode == CPUHalt || c.mode == CPUFatal {
		return CPUResult{Status: c.mode, PC: startPC, IR: c.work[cpuIR]}
	}
	busBefore := c.bus.Snapshot()
	coreBefore := c.core.State()
	c.core.BeginTransaction()
	var mmuBefore KT11State
	if c.mmu != nil {
		mmuBefore = c.mmu.State()
	}

	yield := func(ir uint16) CPUResult {
		request := ExternalRequest{}
		if c.pending != nil {
			request = *c.pending
		}
		c.bus.Restore(busBefore)
		c.core.DiscardTransaction()
		c.core.RestoreState(coreBefore)
		if c.mmu != nil {
			c.mmu.Restore(mmuBefore)
		}
		return CPUResult{Status: CPUYield, PC: startPC, IR: ir, External: request}
	}

	// Power-fail and BR interrupts are accepted at the same architectural
	// boundary as the reference CPU. WAIT remains inside the realization: an
	// eligible request wakes it and enters the trap before the next fetch.
	if c.powerPending || c.interruptEligible(startPSW) {
		vector := uint16(000024)
		acceptIRQ := false
		if !c.powerPending {
			vector = c.irqVector
			acceptIRQ = true
		}
		tr := c.enterTrap(vector, startPC, startPSW)
		if c.pending != nil {
			return yield(0)
		}
		if tr.kind == execFatal {
			c.mode = CPUFatal
			c.core.CommitTransaction()
			copy(c.regs.Words[:cpuRegisterWords], c.work[:])
			return CPUResult{Status: CPUFatal, PC: c.work[cpuPC], IR: c.work[cpuIR], TrapVector: tr.vector}
		}
		if acceptIRQ {
			c.irqLevel, c.irqVector = -1, 0
		} else {
			c.powerPending = false
		}
		c.mode = CPUComplete
		startPC, startPSW = c.work[cpuPC], c.work[cpuPSW]
	} else if c.mode == CPUWait {
		return CPUResult{Status: CPUWait, PC: startPC, IR: c.work[cpuIR]}
	}
	traced := pswT(startPSW)

	ir, f := c.readWordAt(startPC, AccessFetch, modeFromPSW(startPSW), false, false)
	if f == faultYield {
		return yield(0)
	}
	if f != faultNone {
		tr := c.enterTrap(f.vector(), startPC, startPSW)
		if c.pending != nil {
			return yield(0)
		}
		c.core.CommitTransaction()
		copy(c.regs.Words[:cpuRegisterWords], c.work[:])
		c.replay = c.replay[:0]
		if tr.kind == execFatal {
			return CPUResult{Status: CPUFatal, PC: c.work[cpuPC], IR: c.work[cpuIR], TrapVector: tr.vector}
		}
		return CPUResult{Status: CPUComplete, PC: c.work[cpuPC], IR: c.work[cpuIR], TrapVector: f.vector()}
	}
	c.work[cpuIR] = ir
	c.work[cpuPC] = startPC + 2
	oldMode := modeFromPSW(c.work[cpuPSW])

	c.timingEISValid = false
	er := c.executeInstruction(ir)
	executionPC := c.work[cpuPC]
	if c.pending != nil {
		return yield(ir)
	}
	result := CPUResult{Status: CPUComplete, IR: ir}
	switch er.kind {
	case execOK:
		newMode := modeFromPSW(c.work[cpuPSW])
		c.switchStack(oldMode, newMode)
		traceNow := (ir == 0000002 && pswT(c.work[cpuPSW])) || (ir != 0000002 && ir != 0000006 && traced)
		if traceNow {
			tr := c.enterTrap(vectorBPT, c.work[cpuPC], c.work[cpuPSW])
			if c.pending != nil {
				return yield(ir)
			}
			result.TrapVector = vectorBPT
			if tr.kind == execFatal {
				result.Status = CPUFatal
				c.mode = CPUFatal
			}
		}
	case execHalt:
		result.Status = CPUHalt
		c.mode = CPUHalt
	case execWait:
		if traced {
			tr := c.enterTrap(vectorBPT, c.work[cpuPC], c.work[cpuPSW])
			if c.pending != nil {
				return yield(ir)
			}
			result.TrapVector = vectorBPT
			if tr.kind == execFatal {
				result.Status = CPUFatal
				c.mode = CPUFatal
			}
		} else {
			result.Status = CPUWait
			c.mode = CPUWait
		}
	case execReset:
		// RESET is a line transition, not a historical delay. Assert and release
		// INIT as part of this one instruction boundary.
		c.bus.SetINIT(true)
		c.bus.SetINIT(false)
	case execTrap:
		trapPC, trapPSW := c.work[cpuPC], c.work[cpuPSW]
		tr := c.enterTrap(er.vector, trapPC, trapPSW)
		if c.pending != nil {
			return yield(ir)
		}
		result.TrapVector = er.vector
		if tr.kind == execFatal {
			result.Status = CPUFatal
			c.mode = CPUFatal
			result.TrapVector = tr.vector
		}
	case execFatal:
		result.Status = CPUFatal
		c.mode = CPUFatal
		result.TrapVector = er.vector
	}

	if result.Status == CPUComplete {
		c.mode = CPUComplete
	}
	c.core.CommitTransaction()
	copy(c.regs.Words[:cpuRegisterWords], c.work[:])
	c.replay = c.replay[:0]
	c.pending = nil
	result.PC = c.work[cpuPC]
	timing := nominalInstructionTiming(ir, executionPC != startPC+2, c.timingEISSource, c.timingEISValid && er.kind == execOK)
	if timing.known {
		result.ModeledNS = timing.ns
		if c.mmu != nil && c.mmu.Enabled() {
			result.ModeledNS += uint32(timing.cycles) * 150
		}
	}
	return result
}

// Resume supplies the result of the most recent interpreted endpoint request.
// The instruction is replayed from its architectural boundary; already serviced
// external operations are consumed from the replay vector and are never sent to
// the endpoint twice. Direct core traffic remains native throughout.
func (c *CPU) Resume(data uint16, ack bool) CPUResult {
	if c.pending == nil {
		return CPUResult{Status: CPUFatal, PC: c.regs.Words[cpuPC]}
	}
	req := *c.pending
	c.replay = append(c.replay, externalCompletion{Request: req, Data: data, Ack: ack})
	c.pending = nil
	return c.Step()
}

// Timing metadata never delays execution and is not a prerequisite for CPU
// correctness. nominalInstructionTiming mirrors the established reference table
// for the instructions for which DEC timing is defined.

type CPURunResult struct {
	Completed  uint32
	Status     CPUStatus
	PC         uint16
	IR         uint16
	TrapVector uint16
	ModeledNS  uint64
	External   ExternalRequest
}

// Run is a tight host loop over independently completed instructions. It is not
// speculative batching: every Step is an architectural boundary before the next
// fetch begins.
func (c *CPU) Run(limit uint32) CPURunResult {
	out := CPURunResult{Status: CPUComplete, PC: c.regs.Words[cpuPC]}
	for out.Completed < limit {
		r := c.Step()
		out.Status, out.PC, out.IR, out.TrapVector, out.External = r.Status, r.PC, r.IR, r.TrapVector, r.External
		if r.Status == CPUYield {
			return out
		}
		out.Completed++
		out.ModeledNS += uint64(r.ModeledNS)
		if r.Status != CPUComplete {
			return out
		}
	}
	return out
}
