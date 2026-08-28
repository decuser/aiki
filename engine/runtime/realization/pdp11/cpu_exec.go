package pdp11

// Fixed-word KD11-A instruction mechanics.  This file deliberately mirrors the
// reference Aiki CPU's architectural decomposition (decode, addressing, ALU,
// traps) without mirroring its runtime call/event decomposition.

const (
	vectorBus      uint16 = 000004
	vectorReserved uint16 = 000010
	vectorBPT      uint16 = 000014
	vectorIOT      uint16 = 000020
	vectorPower    uint16 = 000024
	vectorEMT      uint16 = 000030
	vectorTrap     uint16 = 000034
	vectorMMU      uint16 = 000250
)

type execKind uint8

const (
	execOK execKind = iota
	execHalt
	execWait
	execReset
	execTrap
	execFatal
)

type execResult struct {
	kind   execKind
	vector uint16
}

type operandKind uint8

const (
	opRegister operandKind = iota
	opMemory
)

type operand struct {
	kind    operandKind
	reg     uint8
	address uint16
	value   uint16
	yellow  bool
}

type operandAccess uint8

const (
	opRead operandAccess = iota
	opModify
	opAddress
)

type busFault uint8

const (
	faultNone busFault = iota
	faultBus
	faultMMU
	faultYield
)

func (f busFault) vector() uint16 {
	if f == faultMMU {
		return vectorMMU
	}
	return vectorBus
}

func pswFlag(p uint16, mask uint16) bool { return p&mask != 0 }
func setPSWFlag(p, mask uint16, on bool) uint16 {
	if on {
		return p | mask
	}
	return p &^ mask
}
func pswT(p uint16) bool         { return p&0020 != 0 }
func pswPriority(p uint16) uint8 { return uint8((p >> 5) & 7) }
func pswPreviousMode(p uint16) Mode {
	switch (p >> 12) & 3 {
	case 0:
		return ModeKernel
	case 3:
		return ModeUser
	default:
		return ModeIllegal
	}
}
func setNZ(p, v uint16, byte bool) uint16 {
	if byte {
		p = setPSWFlag(p, pswN, v&0000200 != 0)
		p = setPSWFlag(p, pswZ, uint8(v) == 0)
		return p
	}
	p = setPSWFlag(p, pswN, v&0100000 != 0)
	p = setPSWFlag(p, pswZ, v == 0)
	return p
}
func maskWidth(v uint16, byte bool) uint16 {
	if byte {
		return uint16(uint8(v))
	}
	return v
}
func signWidth(v uint16, byte bool) bool {
	if byte {
		return v&0000200 != 0
	}
	return v&0100000 != 0
}
func zeroWidth(v uint16, byte bool) bool {
	if byte {
		return uint8(v) == 0
	}
	return v == 0
}

func (c *CPU) physicalMode(va uint16, access Access, mode Mode, destination bool) (uint32, busFault) {
	if c.mmu == nil {
		return barePhysical(va), faultNone
	}
	t := c.mmu.Translate(va, access, mode, destination)
	if t.Abort {
		return t.PA, faultMMU
	}
	return t.PA, faultNone
}

func (c *CPU) internalCycle(cycle Cycle, pa uint32, data uint16) (uint16, bool) {
	if c.mmu != nil && c.mmu.Internal(pa) {
		switch cycle {
		case DATI, DATIP:
			return c.mmu.ReadInternal(pa)
		case DATO:
			return 0, c.mmu.WriteInternal(pa, data)
		case DATOB:
			old, ok := c.mmu.ReadInternal(pa &^ 1)
			if !ok {
				return 0, false
			}
			if pa&1 == 0 {
				old = (old & 0xff00) | (data & 0x00ff)
			} else {
				old = (old & 0x00ff) | (data & 0xff00)
			}
			return 0, c.mmu.WriteInternal(pa&^1, old)
		}
	}
	if pa != 0777776 && pa != 0777777 {
		return 0, false
	}
	old := c.work[cpuPSW]
	switch cycle {
	case DATI, DATIP:
		return old, true
	case DATO:
		incoming := data
		// Explicit references cannot load T. User explicit PS references retain
		// the mode fields, matching processor.ai::_explicit_ps_word.
		incoming = setPSWFlag(incoming, 0020, pswT(old))
		if modeFromPSW(old) == ModeUser {
			incoming = (incoming & 0007777) | (old & 0170000)
		}
		c.work[cpuPSW] = incoming
		return 0, true
	case DATOB:
		incoming := old
		if pa&1 == 0 {
			incoming = (old & 0177400) | uint16(uint8(data))
		} else {
			incoming = (old & 0000377) | (data & 0177400)
		}
		incoming = setPSWFlag(incoming, 0020, pswT(old))
		if modeFromPSW(old) == ModeUser {
			incoming = (incoming & 0007777) | (old & 0170000)
		}
		c.work[cpuPSW] = incoming
		return 0, true
	}
	return 0, true
}

func (c *CPU) cycleMode(va uint16, access Access, mode Mode, destination bool, cycle Cycle, data uint16) (uint16, busFault) {
	pa, f := c.physicalMode(va, access, mode, destination)
	if f != faultNone {
		return 0, f
	}
	if v, ok := c.internalCycle(cycle, pa, data); ok {
		return v, faultNone
	}
	if c.replayCursor < len(c.replay) {
		x := c.replay[c.replayCursor]
		if x.Request.Cycle == cycle && x.Request.Address == pa && x.Request.Data == data {
			c.replayCursor++
			r := c.bus.CompleteExternal(1, cycle, pa, data, x.Data, x.Ack)
			if r.Status != Complete {
				return 0, faultBus
			}
			return r.Data, faultNone
		}
	}
	r := c.bus.Cycle(1, cycle, pa, data)
	if r.Status == Yield {
		if c.replayCursor < len(c.replay) {
			// A saved endpoint completion was not encountered in the same
			// architectural order during deterministic instruction replay.
			return 0, faultBus
		}
		c.pending = &ExternalRequest{Cycle: cycle, Address: pa, Data: data, Endpoint: uint32(r.Endpoint), Offset: r.Offset}
		return 0, faultYield
	}
	if r.Status != Complete {
		return 0, faultBus
	}
	return r.Data, faultNone
}

func (c *CPU) readWordAt(va uint16, access Access, mode Mode, destination bool, modify bool) (uint16, busFault) {
	if va&1 != 0 {
		return 0, faultBus
	}
	cycle := DATI
	if modify {
		cycle = DATIP
	}
	return c.cycleMode(va, access, mode, destination, cycle, 0)
}
func (c *CPU) readByteAt(va uint16, access Access, mode Mode, destination bool, modify bool) (uint16, busFault) {
	cycle := DATI
	if modify {
		cycle = DATIP
	}
	v, f := c.cycleMode(va, access, mode, destination, cycle, 0)
	if f != faultNone {
		return 0, f
	}
	if va&1 != 0 {
		return uint16(uint8(v >> 8)), faultNone
	}
	return uint16(uint8(v)), faultNone
}
func (c *CPU) writeWordAt(va, value uint16, mode Mode, destination bool) busFault {
	if va&1 != 0 {
		return faultBus
	}
	_, f := c.cycleMode(va, AccessWrite, mode, destination, DATO, value)
	return f
}
func (c *CPU) writeByteAt(va, value uint16, mode Mode, destination bool) busFault {
	data := uint16(uint8(value))
	if va&1 != 0 {
		data <<= 8
	}
	_, f := c.cycleMode(va, AccessWrite, mode, destination, DATOB, data)
	return f
}

func stackZone(mode Mode, address uint16) uint8 {
	if mode == ModeUser {
		return 0
	}
	if address < 0000340 {
		return 2
	}
	if address < 0000400 {
		return 1
	}
	return 0
}
func stackReference(mode Mode, reg, addrMode uint8, access operandAccess, address uint16) uint8 {
	if reg != 6 || access == opRead {
		return 0
	}
	if addrMode != 1 && addrMode != 2 && addrMode != 4 && addrMode != 6 {
		return 0
	}
	return stackZone(mode, address)
}

func delta(reg uint8, byte bool) uint16 {
	if !byte || reg >= 6 {
		return 2
	}
	return 1
}

func (c *CPU) resolve(spec uint8, byte bool, access operandAccess, finalDestination bool) (operand, busFault, bool) {
	mode := spec >> 3
	reg := spec & 7
	base := c.work[reg]
	cmode := modeFromPSW(c.work[cpuPSW])
	makeOp := func(kind operandKind, address, value uint16) (operand, busFault, bool) {
		z := stackReference(cmode, reg, mode, access, address)
		if z == 2 {
			return operand{}, faultBus, true
		}
		return operand{kind: kind, reg: reg, address: address, value: value, yellow: z == 1}, faultNone, false
	}
	read := func(address uint16, modify bool) (uint16, busFault) {
		if byte {
			return c.readByteAt(address, func() Access {
				if modify {
					return AccessModify
				}
				return AccessRead
			}(), cmode, finalDestination, modify)
		}
		return c.readWordAt(address, func() Access {
			if modify {
				return AccessModify
			}
			return AccessRead
		}(), cmode, finalDestination, modify)
	}
	switch mode {
	case 0:
		v := c.work[reg]
		if byte {
			v = uint16(uint8(v))
		}
		return makeOp(opRegister, base, v)
	case 1:
		if access == opAddress {
			return makeOp(opMemory, base, 0)
		}
		v, f := read(base, access == opModify)
		if f != faultNone {
			return operand{}, f, false
		}
		return makeOp(opMemory, base, v)
	case 2:
		address := base
		c.work[reg] = base + delta(reg, byte)
		if access == opAddress {
			return makeOp(opMemory, address, 0)
		}
		v, f := read(address, access == opModify)
		if f != faultNone {
			return operand{}, f, false
		}
		return makeOp(opMemory, address, v)
	case 3:
		ptr, f := c.readWordAt(base, AccessRead, cmode, false, false)
		if f != faultNone {
			return operand{}, f, false
		}
		c.work[reg] = base + 2
		if access == opAddress {
			return makeOp(opMemory, ptr, 0)
		}
		v, f := read(ptr, access == opModify)
		if f != faultNone {
			return operand{}, f, false
		}
		return makeOp(opMemory, ptr, v)
	case 4:
		address := base - delta(reg, byte)
		c.work[reg] = address
		if access == opAddress {
			return makeOp(opMemory, address, 0)
		}
		v, f := read(address, access == opModify)
		if f != faultNone {
			return operand{}, f, false
		}
		return makeOp(opMemory, address, v)
	case 5:
		ptrAddr := base - 2
		c.work[reg] = ptrAddr
		ptr, f := c.readWordAt(ptrAddr, AccessRead, cmode, false, false)
		if f != faultNone {
			return operand{}, f, false
		}
		if access == opAddress {
			return makeOp(opMemory, ptr, 0)
		}
		v, f := read(ptr, access == opModify)
		if f != faultNone {
			return operand{}, f, false
		}
		return makeOp(opMemory, ptr, v)
	case 6, 7:
		extAddr := c.work[cpuPC]
		ext, f := c.readWordAt(extAddr, AccessRead, cmode, false, false)
		if f != faultNone {
			return operand{}, f, false
		}
		c.work[cpuPC] = extAddr + 2
		indexBase := base
		if reg == 7 {
			indexBase = c.work[cpuPC]
		}
		address := indexBase + ext
		if mode == 7 {
			ptr, f := c.readWordAt(address, AccessRead, cmode, false, false)
			if f != faultNone {
				return operand{}, f, false
			}
			address = ptr
		}
		if access == opAddress {
			return makeOp(opMemory, address, 0)
		}
		v, f := read(address, access == opModify)
		if f != faultNone {
			return operand{}, f, false
		}
		return makeOp(opMemory, address, v)
	}
	return operand{}, faultBus, false
}

func (c *CPU) writeOperand(o operand, byte bool, value uint16, movb bool) busFault {
	if o.kind == opRegister {
		if !byte {
			c.work[o.reg] = value
			return faultNone
		}
		if movb {
			c.work[o.reg] = uint16(int16(int8(uint8(value))))
			return faultNone
		}
		c.work[o.reg] = (c.work[o.reg] & 0177400) | uint16(uint8(value))
		return faultNone
	}
	mode := modeFromPSW(c.work[cpuPSW])
	if byte {
		return c.writeByteAt(o.address, value, mode, true)
	}
	return c.writeWordAt(o.address, value, mode, true)
}

func aluDouble(p uint16, major uint16, src, dst uint16) (uint16, uint16, bool) {
	byte := major >= 9 && major <= 13
	s := src
	d := dst
	if byte {
		s = uint16(uint8(src))
		d = uint16(uint8(dst))
	}
	switch major {
	case 1, 9: // MOV/B
		r := s
		p = setNZ(p, r, byte)
		p = setPSWFlag(p, pswV, false)
		return r, p, true
	case 2, 10: // CMP/B: source - destination in reference implementation
		r := s - d
		p = setNZ(p, r, byte)
		sa, sb, sr := signWidth(s, byte), signWidth(d, byte), signWidth(r, byte)
		p = setPSWFlag(p, pswV, sa != sb && sb == sr)
		p = setPSWFlag(p, pswC, uint32(s) < uint32(d))
		return r, p, false
	case 3, 11:
		r := s & d
		p = setNZ(p, r, byte)
		p = setPSWFlag(p, pswV, false)
		return r, p, false
	case 4, 12:
		r := d &^ s
		r = maskWidth(r, byte)
		p = setNZ(p, r, byte)
		p = setPSWFlag(p, pswV, false)
		return r, p, true
	case 5, 13:
		r := d | s
		r = maskWidth(r, byte)
		p = setNZ(p, r, byte)
		p = setPSWFlag(p, pswV, false)
		return r, p, true
	case 6:
		sum := uint32(d) + uint32(s)
		r := uint16(sum)
		p = setNZ(p, r, false)
		sd, ss, sr := d&0100000 != 0, s&0100000 != 0, r&0100000 != 0
		p = setPSWFlag(p, pswV, sd == ss && sd != sr)
		p = setPSWFlag(p, pswC, sum > 0xffff)
		return r, p, true
	case 14:
		r := d - s
		p = setNZ(p, r, false)
		sd, ss, sr := d&0100000 != 0, s&0100000 != 0, r&0100000 != 0
		p = setPSWFlag(p, pswV, sd != ss && sd != sr)
		p = setPSWFlag(p, pswC, d < s)
		return r, p, true
	}
	return 0, p, false
}

func aluSingle(p uint16, opcode uint16, dst uint16, byte bool) (uint16, uint16, bool) {
	d := maskWidth(dst, byte)
	r := d
	switch opcode {
	case 0050:
		r = 0
		p = setPSWFlag(p, pswN, false)
		p = setPSWFlag(p, pswZ, true)
		p = setPSWFlag(p, pswV, false)
		p = setPSWFlag(p, pswC, false)
	case 0051:
		r = maskWidth(^d, byte)
		p = setNZ(p, r, byte)
		p = setPSWFlag(p, pswV, false)
		p = setPSWFlag(p, pswC, true)
	case 0052:
		r = maskWidth(d+1, byte)
		p = setNZ(p, r, byte)
		if byte {
			p = setPSWFlag(p, pswV, r == 0000200)
		} else {
			p = setPSWFlag(p, pswV, r == 0100000)
		}
	case 0053:
		r = maskWidth(d-1, byte)
		p = setNZ(p, r, byte)
		if byte {
			p = setPSWFlag(p, pswV, r == 0000177)
		} else {
			p = setPSWFlag(p, pswV, r == 0077777)
		}
	case 0054:
		r = maskWidth(0-d, byte)
		p = setNZ(p, r, byte)
		if byte {
			p = setPSWFlag(p, pswV, r == 0000200)
		} else {
			p = setPSWFlag(p, pswV, r == 0100000)
		}
		p = setPSWFlag(p, pswC, !zeroWidth(r, byte))
	case 0055:
		cin := pswFlag(p, pswC)
		if cin {
			r = maskWidth(d+1, byte)
		}
		p = setNZ(p, r, byte)
		ov, co := false, false
		if cin {
			if byte {
				ov = d == 0000177
				co = d == 0000377
			} else {
				ov = d == 0077777
				co = d == 0177777
			}
		}
		p = setPSWFlag(p, pswV, ov)
		p = setPSWFlag(p, pswC, co)
	case 0056:
		cin := pswFlag(p, pswC)
		if cin {
			r = maskWidth(d-1, byte)
		}
		p = setNZ(p, r, byte)
		if byte {
			p = setPSWFlag(p, pswV, r == 0000200)
		} else {
			p = setPSWFlag(p, pswV, r == 0100000)
		}
		p = setPSWFlag(p, pswC, !(cin && zeroWidth(d, byte)))
	case 0057:
		p = setNZ(p, d, byte)
		p = setPSWFlag(p, pswV, false)
		p = setPSWFlag(p, pswC, false)
		return d, p, false
	case 0060:
		cin := pswFlag(p, pswC)
		cout := d&1 != 0
		r = d >> 1
		if cin {
			if byte {
				r |= 0000200
			} else {
				r |= 0100000
			}
		}
		r = maskWidth(r, byte)
		p = setNZ(p, r, byte)
		p = setPSWFlag(p, pswC, cout)
		p = setPSWFlag(p, pswV, signWidth(r, byte) != cout)
	case 0061:
		cin := pswFlag(p, pswC)
		cout := signWidth(d, byte)
		r = maskWidth(d<<1, byte)
		if cin {
			r |= 1
		}
		p = setNZ(p, r, byte)
		p = setPSWFlag(p, pswC, cout)
		p = setPSWFlag(p, pswV, signWidth(r, byte) != cout)
	case 0062:
		cout := d&1 != 0
		sign := signWidth(d, byte)
		r = d >> 1
		if sign {
			if byte {
				r |= 0000200
			} else {
				r |= 0100000
			}
		}
		r = maskWidth(r, byte)
		p = setNZ(p, r, byte)
		p = setPSWFlag(p, pswC, cout)
		p = setPSWFlag(p, pswV, signWidth(r, byte) != cout)
	case 0063:
		cout := signWidth(d, byte)
		r = maskWidth(d<<1, byte)
		p = setNZ(p, r, byte)
		p = setPSWFlag(p, pswC, cout)
		p = setPSWFlag(p, pswV, signWidth(r, byte) != cout)
	case 0067:
		if pswFlag(p, pswN) {
			r = 0177777
		} else {
			r = 0
		}
		p = setNZ(p, r, false)
	default:
		return 0, p, false
	}
	return r, p, true
}

func branchTaken(p, base uint16) bool {
	n, z, v, cc := pswFlag(p, pswN), pswFlag(p, pswZ), pswFlag(p, pswV), pswFlag(p, pswC)
	switch base {
	case 0000400:
		return true
	case 0001000:
		return !z
	case 0001400:
		return z
	case 0002000:
		return n == v
	case 0002400:
		return n != v
	case 0003000:
		return !z && n == v
	case 0003400:
		return z || n != v
	case 0100000:
		return !n
	case 0100400:
		return n
	case 0101000:
		return !cc && !z
	case 0101400:
		return cc || z
	case 0102000:
		return !v
	case 0102400:
		return v
	case 0103000:
		return !cc
	case 0103400:
		return cc
	}
	return false
}

func (c *CPU) push(value uint16) (busFault, bool, bool) {
	sp := c.work[cpuSP] - 2
	zone := stackZone(modeFromPSW(c.work[cpuPSW]), sp)
	if zone == 2 {
		return faultBus, false, true
	}
	c.work[cpuSP] = sp
	f := c.writeWordAt(sp, value, modeFromPSW(c.work[cpuPSW]), true)
	return f, zone == 1, false
}
func (c *CPU) pop() (uint16, busFault) {
	sp := c.work[cpuSP]
	v, f := c.readWordAt(sp, AccessRead, modeFromPSW(c.work[cpuPSW]), false, false)
	if f == faultNone {
		c.work[cpuSP] = sp + 2
	}
	return v, f
}

func (c *CPU) stackValue(mode Mode) uint16 {
	cur := modeFromPSW(c.work[cpuPSW])
	if c.mmu == nil || mode == cur {
		return c.work[cpuSP]
	}
	s := c.mmu.State()
	if mode == ModeKernel {
		return s.KSP
	}
	if mode == ModeUser {
		return s.USP
	}
	return c.work[cpuSP]
}
func (c *CPU) writeStackValue(mode Mode, v uint16) {
	cur := modeFromPSW(c.work[cpuPSW])
	if c.mmu == nil || mode == cur {
		c.work[cpuSP] = v
		return
	}
	s := c.mmu.State()
	if mode == ModeKernel {
		s.KSP = v
	}
	if mode == ModeUser {
		s.USP = v
	}
	c.mmu.Restore(s)
}
func (c *CPU) switchStack(oldMode, newMode Mode) {
	if c.mmu == nil || oldMode == newMode || (oldMode != ModeKernel && oldMode != ModeUser) || (newMode != ModeKernel && newMode != ModeUser) {
		return
	}
	s := c.mmu.State()
	if oldMode == ModeKernel {
		s.KSP = c.work[cpuSP]
	} else {
		s.USP = c.work[cpuSP]
	}
	if newMode == ModeKernel {
		c.work[cpuSP] = s.KSP
	} else {
		c.work[cpuSP] = s.USP
	}
	c.mmu.Restore(s)
}

func (c *CPU) enterTrap(vector, oldPC, oldPSW uint16) execResult {
	oldMode := modeFromPSW(oldPSW)
	pc, f := c.readWordAt(vector, AccessRead, ModeKernel, false, false)
	if f != faultNone {
		return execResult{kind: execFatal, vector: vectorBus}
	}
	pv, f := c.readWordAt(vector+2, AccessRead, ModeKernel, false, false)
	if f != faultNone {
		return execResult{kind: execFatal, vector: vectorBus}
	}
	newPS := pv & 0147777
	if oldMode == ModeUser {
		newPS |= 0030000
	}
	c.work[cpuPC] = pc
	c.work[cpuPSW] = newPS
	c.switchStack(oldMode, modeFromPSW(newPS))
	if f, _, red := c.push(oldPSW); f != faultNone || red {
		return execResult{kind: execFatal, vector: vectorBus}
	}
	if f, _, red := c.push(oldPC); f != faultNone || red {
		return execResult{kind: execFatal, vector: vectorBus}
	}
	return execResult{kind: execOK, vector: vector}
}

func (c *CPU) executeInstruction(ir uint16) execResult {
	p := c.work[cpuPSW]
	major := ir >> 12
	// Double operand families.
	if (major >= 1 && major <= 6) || (major >= 9 && major <= 14) {
		byte := major >= 9 && major <= 13
		src, f, red := c.resolve(uint8((ir>>6)&077), byte, opRead, false)
		if red {
			return execResult{kind: execTrap, vector: vectorBus}
		}
		if f != faultNone {
			return execResult{kind: execTrap, vector: f.vector()}
		}
		access := opModify
		if major == 1 || major == 9 {
			access = opAddress
		}
		if major == 2 || major == 3 || major == 10 || major == 11 {
			access = opRead
		}
		dst, f, red := c.resolve(uint8(ir&077), byte, access, true)
		if red {
			return execResult{kind: execTrap, vector: vectorBus}
		}
		if f != faultNone {
			return execResult{kind: execTrap, vector: f.vector()}
		}
		v, np, write := aluDouble(p, major, src.value, dst.value)
		c.work[cpuPSW] = np
		if write {
			if f := c.writeOperand(dst, byte, v, major == 9); f != faultNone {
				return execResult{kind: execTrap, vector: f.vector()}
			}
		}
		if dst.yellow {
			return execResult{kind: execTrap, vector: vectorBus}
		}
		return execResult{kind: execOK}
	}
	base10 := ir & 0177700
	base8 := ir & 0177400
	// Word/byte single operand.
	byte := false
	single := false
	normalized := base10
	if major == 0 && ((base10 >= 0005000 && base10 < 0006400) || base10 == 0006700) {
		single = true
	}
	if major == 8 && (base10 >= 0105000 && base10 < 0106400) {
		single = true
		byte = true
		normalized -= 0100000
	}
	if single {
		opcode := normalized / 0000100
		access := opModify
		if opcode == 0050 || opcode == 0067 {
			access = opAddress
		}
		if opcode == 0057 {
			access = opRead
		}
		dst, f, red := c.resolve(uint8(ir&077), byte, access, true)
		if red {
			return execResult{kind: execTrap, vector: vectorBus}
		}
		if f != faultNone {
			return execResult{kind: execTrap, vector: f.vector()}
		}
		v, np, write := aluSingle(p, opcode, dst.value, byte)
		c.work[cpuPSW] = np
		if write {
			if f := c.writeOperand(dst, byte, v, false); f != faultNone {
				return execResult{kind: execTrap, vector: f.vector()}
			}
		}
		if dst.yellow {
			return execResult{kind: execTrap, vector: vectorBus}
		}
		return execResult{kind: execOK}
	}
	// Branches.
	if (base8 >= 0000400 && base8 < 0004000) || (base8 >= 0100000 && base8 < 0104000) {
		if branchTaken(p, base8) {
			off := int16(int8(uint8(ir)))
			c.work[cpuPC] = uint16(int32(c.work[cpuPC]) + int32(off)*2)
		}
		return execResult{kind: execOK}
	}
	// JMP
	if ir&0177700 == 0000100 {
		if (ir&077)>>3 == 0 {
			return execResult{kind: execTrap, vector: vectorBus}
		}
		dst, f, red := c.resolve(uint8(ir&077), false, opAddress, false)
		if red {
			return execResult{kind: execTrap, vector: vectorBus}
		}
		if f != faultNone {
			return execResult{kind: execTrap, vector: f.vector()}
		}
		c.work[cpuPC] = dst.address
		if dst.yellow {
			return execResult{kind: execTrap, vector: vectorBus}
		}
		return execResult{kind: execOK}
	}
	// JSR
	if ir&0177000 == 0004000 {
		if (ir&077)>>3 == 0 {
			return execResult{kind: execTrap, vector: vectorBus}
		}
		dst, f, red := c.resolve(uint8(ir&077), false, opAddress, false)
		if red {
			return execResult{kind: execTrap, vector: vectorBus}
		}
		if f != faultNone {
			return execResult{kind: execTrap, vector: f.vector()}
		}
		link := uint8((ir >> 6) & 7)
		saved := c.work[link]
		if f, y, red := c.push(saved); red {
			return execResult{kind: execTrap, vector: vectorBus}
		} else if f != faultNone {
			return execResult{kind: execTrap, vector: f.vector()}
		} else {
			c.work[link] = c.work[cpuPC]
			c.work[cpuPC] = dst.address
			if y || dst.yellow {
				return execResult{kind: execTrap, vector: vectorBus}
			}
		}
		return execResult{kind: execOK}
	}
	// RTS
	if ir&0177770 == 0000200 {
		link := uint8(ir & 7)
		next := c.work[link]
		v, f := c.pop()
		if f != faultNone {
			return execResult{kind: execTrap, vector: f.vector()}
		}
		c.work[cpuPC] = next
		c.work[link] = v
		return execResult{kind: execOK}
	}
	// SWAB
	if base10 == 0000300 {
		dst, f, red := c.resolve(uint8(ir&077), false, opModify, true)
		if red {
			return execResult{kind: execTrap, vector: vectorBus}
		}
		if f != faultNone {
			return execResult{kind: execTrap, vector: f.vector()}
		}
		v := (dst.value >> 8) | (dst.value << 8)
		np := setNZ(p, v, true)
		np = setPSWFlag(np, pswV, false)
		np = setPSWFlag(np, pswC, false)
		c.work[cpuPSW] = np
		if f := c.writeOperand(dst, false, v, false); f != faultNone {
			return execResult{kind: execTrap, vector: f.vector()}
		}
		return execResult{kind: execOK}
	}
	// MARK
	if base10 == 0006400 {
		count := ir & 077
		c.work[cpuSP] += count * 2
		c.work[cpuPC] = c.work[cpuR5]
		v, f := c.pop()
		if f != faultNone {
			return execResult{kind: execTrap, vector: f.vector()}
		}
		c.work[cpuR5] = v
		return execResult{kind: execOK}
	}
	// SOB
	if ir&0177000 == 0077000 {
		g := uint8((ir >> 6) & 7)
		c.work[g]--
		if c.work[g] != 0 {
			c.work[cpuPC] -= (ir & 077) * 2
		}
		return execResult{kind: execOK}
	}
	// XOR
	if ir&0177000 == 0074000 {
		g := uint8((ir >> 6) & 7)
		dst, f, red := c.resolve(uint8(ir&077), false, opModify, true)
		if red {
			return execResult{kind: execTrap, vector: vectorBus}
		}
		if f != faultNone {
			return execResult{kind: execTrap, vector: f.vector()}
		}
		v := c.work[g] ^ dst.value
		np := setNZ(p, v, false)
		np = setPSWFlag(np, pswV, false)
		c.work[cpuPSW] = np
		if f := c.writeOperand(dst, false, v, false); f != faultNone {
			return execResult{kind: execTrap, vector: f.vector()}
		}
		return execResult{kind: execOK}
	}
	// EIS 070xxx..073xxx (KE11-E is the configured Gate-1 processor option).
	if ir >= 0070000 && ir < 0074000 {
		return c.executeEIS(ir)
	}
	// SPL
	if ir >= 0000230 && ir < 0000240 {
		if modeFromPSW(p) != ModeUser {
			c.work[cpuPSW] = (p &^ 0000340) | ((ir & 7) << 5)
		}
		return execResult{kind: execOK}
	}
	// condition-code clear/set group
	if ir >= 0000240 && ir < 0000300 {
		bits := ir & 017
		setting := ir&020 != 0
		for i := uint(0); i < 4; i++ {
			if bits&(1<<i) != 0 {
				c.work[cpuPSW] = setPSWFlag(c.work[cpuPSW], 1<<i, setting)
			}
		}
		return execResult{kind: execOK}
	}
	// MFPI/MFPD and MTPI/MTPD.  11/40 has no split I/D spaces, so paired forms share mechanics.
	if base10 == 0006500 || base10 == 0106500 {
		return c.executeMFPI(ir)
	}
	if base10 == 0006600 || base10 == 0106600 {
		return c.executeMTPI(ir)
	}
	// Misc processor/trap instructions.
	switch ir {
	case 0000000:
		if modeFromPSW(p) == ModeUser {
			return execResult{kind: execTrap, vector: vectorReserved}
		}
		return execResult{kind: execHalt}
	case 0000001:
		return execResult{kind: execWait}
	case 0000002, 0000006:
		old := p
		pc, f := c.pop()
		if f != faultNone {
			return execResult{kind: execTrap, vector: f.vector()}
		}
		np, f := c.pop()
		if f != faultNone {
			return execResult{kind: execTrap, vector: f.vector()}
		}
		if modeFromPSW(old) == ModeUser {
			np = (old & 0177740) | (np & 0000037)
		}
		c.work[cpuPC] = pc
		c.work[cpuPSW] = np
		return execResult{kind: execOK}
	case 0000003:
		return execResult{kind: execTrap, vector: vectorBPT}
	case 0000004:
		return execResult{kind: execTrap, vector: vectorIOT}
	case 0000005:
		if modeFromPSW(p) == ModeUser {
			return execResult{kind: execOK}
		}
		return execResult{kind: execReset}
	}
	if ir >= 0104000 && ir < 0104400 {
		return execResult{kind: execTrap, vector: vectorEMT}
	}
	if ir >= 0104400 && ir < 0105000 {
		return execResult{kind: execTrap, vector: vectorTrap}
	}
	return execResult{kind: execTrap, vector: vectorReserved}
}

func (c *CPU) executeMFPI(ir uint16) execResult {
	cur := modeFromPSW(c.work[cpuPSW])
	prev := pswPreviousMode(c.work[cpuPSW])
	spec := uint8(ir & 077)
	var value uint16
	if spec>>3 == 0 {
		g := spec & 7
		if g == 6 {
			value = c.stackValue(prev)
		} else {
			value = c.work[g]
		}
	} else {
		op, f, red := c.resolve(spec, false, opAddress, false)
		if red {
			return execResult{kind: execTrap, vector: vectorBus}
		}
		if f != faultNone {
			return execResult{kind: execTrap, vector: f.vector()}
		}
		v, f := c.readWordAt(op.address, AccessRead, prev, false, false)
		if f != faultNone {
			return execResult{kind: execTrap, vector: f.vector()}
		}
		value = v
	}
	f, y, red := c.push(value)
	if red {
		return execResult{kind: execTrap, vector: vectorBus}
	}
	if f != faultNone {
		return execResult{kind: execTrap, vector: f.vector()}
	}
	p := setNZ(c.work[cpuPSW], value, false)
	p = setPSWFlag(p, pswV, false)
	c.work[cpuPSW] = p
	if y {
		return execResult{kind: execTrap, vector: vectorBus}
	}
	_ = cur
	return execResult{kind: execOK}
}
func (c *CPU) executeMTPI(ir uint16) execResult {
	cur := modeFromPSW(c.work[cpuPSW])
	prev := pswPreviousMode(c.work[cpuPSW])
	value, f := c.pop()
	if f != faultNone {
		return execResult{kind: execTrap, vector: f.vector()}
	}
	spec := uint8(ir & 077)
	if spec>>3 == 0 {
		g := spec & 7
		if g == 6 {
			c.writeStackValue(prev, value)
		} else {
			c.work[g] = value
		}
	} else {
		op, f, red := c.resolve(spec, false, opAddress, false)
		if red {
			return execResult{kind: execTrap, vector: vectorBus}
		}
		if f != faultNone {
			return execResult{kind: execTrap, vector: f.vector()}
		}
		if f := c.writeWordAt(op.address, value, prev, true); f != faultNone {
			return execResult{kind: execTrap, vector: f.vector()}
		}
	}
	p := setNZ(c.work[cpuPSW], value, false)
	p = setPSWFlag(p, pswV, false)
	c.work[cpuPSW] = p
	_ = cur
	return execResult{kind: execOK}
}

func signed16(v uint16) int32 { return int32(int16(v)) }
func signed6(v uint16) int {
	x := int(v & 077)
	if x >= 32 {
		x -= 64
	}
	return x
}
func (c *CPU) executeEIS(ir uint16) execResult {
	g := uint8((ir >> 6) & 7)
	src, f, red := c.resolve(uint8(ir&077), false, opRead, false)
	if red {
		return execResult{kind: execTrap, vector: vectorBus}
	}
	if f != faultNone {
		return execResult{kind: execTrap, vector: f.vector()}
	}
	c.timingEISSource = src.value
	c.timingEISValid = true
	p := c.work[cpuPSW]
	switch (ir >> 9) & 0177 {
	case 56: // MUL
		prod := int64(int16(c.work[g])) * int64(int16(src.value))
		pattern := uint32(int32(prod))
		hi, lo := uint16(pattern>>16), uint16(pattern)
		if g&1 == 0 {
			c.work[g] = hi
			c.work[(g+1)&7] = lo
		} else {
			c.work[g] = lo
		}
		p = setPSWFlag(p, pswN, prod < 0)
		p = setPSWFlag(p, pswZ, prod == 0)
		p = setPSWFlag(p, pswV, false)
		p = setPSWFlag(p, pswC, prod < -32768 || prod > 32767)
	case 57: // DIV
		if g&1 != 0 {
			return execResult{kind: execTrap, vector: vectorReserved}
		}
		divisor := int32(int16(src.value))
		if divisor == 0 {
			p = setPSWFlag(p, pswV, true)
			p = setPSWFlag(p, pswC, true)
			c.work[cpuPSW] = p
			return execResult{kind: execOK}
		}
		dividend := int32(int16(c.work[g]))*65536 + int32(c.work[g+1])
		q := dividend / divisor
		if q < -32768 || q > 32767 {
			p = setPSWFlag(p, pswV, true)
			p = setPSWFlag(p, pswC, false)
			c.work[cpuPSW] = p
			return execResult{kind: execOK}
		}
		rem := dividend - q*divisor
		c.work[g] = uint16(int16(q))
		c.work[g+1] = uint16(int16(rem))
		p = setPSWFlag(p, pswN, q < 0)
		p = setPSWFlag(p, pswZ, q == 0)
		p = setPSWFlag(p, pswV, false)
		p = setPSWFlag(p, pswC, false)
	case 58: // ASH
		count := signed6(src.value)
		v := c.work[g]
		carry, ov := false, false
		if count > 0 {
			for i := 0; i < count; i++ {
				before := v&0100000 != 0
				carry = before
				v <<= 1
				if before != (v&0100000 != 0) {
					ov = true
				}
			}
		} else {
			for i := 0; i < -count; i++ {
				carry = v&1 != 0
				neg := v&0100000 != 0
				v >>= 1
				if neg {
					v |= 0100000
				}
			}
		}
		c.work[g] = v
		p = setPSWFlag(p, pswN, v&0100000 != 0)
		p = setPSWFlag(p, pswZ, v == 0)
		p = setPSWFlag(p, pswV, ov)
		p = setPSWFlag(p, pswC, carry)
	case 59: // ASHC
		count := signed6(src.value)
		if g&1 != 0 && count < 0 {
			v := c.work[g]
			steps := -count
			if steps > 16 {
				steps = 16
			}
			carry := false
			for i := 0; i < steps; i++ {
				carry = v&1 != 0
				v >>= 1
				if carry {
					v |= 0100000
				}
			}
			c.work[g] = v
			p = setPSWFlag(p, pswN, v&0100000 != 0)
			p = setPSWFlag(p, pswZ, v == 0)
			p = setPSWFlag(p, pswV, false)
			p = setPSWFlag(p, pswC, carry)
			break
		}
		lowreg := g + 1
		if g&1 != 0 {
			lowreg = g
		}
		v := uint32(c.work[g])<<16 | uint32(c.work[lowreg])
		carry, ov := false, false
		if count > 0 {
			for i := 0; i < count; i++ {
				before := v&0x80000000 != 0
				carry = before
				v <<= 1
				if before != (v&0x80000000 != 0) {
					ov = true
				}
			}
		} else {
			for i := 0; i < -count; i++ {
				carry = v&1 != 0
				neg := v&0x80000000 != 0
				v >>= 1
				if neg {
					v |= 0x80000000
				}
			}
		}
		c.work[g] = uint16(v >> 16)
		c.work[lowreg] = uint16(v)
		p = setPSWFlag(p, pswN, v&0x80000000 != 0)
		p = setPSWFlag(p, pswZ, v == 0)
		p = setPSWFlag(p, pswV, ov)
		p = setPSWFlag(p, pswC, carry)
	default:
		return execResult{kind: execTrap, vector: vectorReserved}
	}
	c.work[cpuPSW] = p
	return execResult{kind: execOK}
}
