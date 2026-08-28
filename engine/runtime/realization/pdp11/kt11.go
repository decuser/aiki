package pdp11

// Compact provider-private KT11-D realization. It mirrors the reference
// component's architectural state, but translation operates directly on fixed
// machine words rather than Aiki lists/events.

type Access uint8

const (
	AccessFetch Access = iota
	AccessRead
	AccessModify
	AccessWrite
)

type Mode uint8

const (
	ModeKernel Mode = iota
	ModeIllegal
	ModeUser = 3
)

const (
	ktSR0NR     uint16 = 0100000
	ktSR0PL     uint16 = 0040000
	ktSR0RO     uint16 = 0020000
	ktSR0Abort  uint16 = 0160000
	ktSR0Maint  uint16 = 0000400
	ktSR0Enable uint16 = 0000001
	ktPDRPLF    uint16 = 0077400
	ktPDRW      uint16 = 0000100
	ktPDRED     uint16 = 0000010
	ktPDRACF    uint16 = 0000006
	ktPARMask   uint16 = 0007777
)

type KT11State struct {
	KPAR         [8]uint16
	KPDR         [8]uint16
	UPAR         [8]uint16
	UPDR         [8]uint16
	SR0          uint16
	SR2          uint16
	Frozen       bool
	LastVA       uint16
	LastPA       uint32
	LastAccess   Access
	LastMode     Mode
	Translations uint64
	Aborts       uint64
	KSP          uint16
	USP          uint16
}

type KT11 struct{ state KT11State }

func NewKT11(state KT11State) *KT11 { return &KT11{state: state} }
func (k *KT11) State() KT11State    { return k.state }
func (k *KT11) Restore(s KT11State) { k.state = s }
func (k *KT11) Enabled() bool       { return k.state.SR0&ktSR0Enable != 0 }
func (k *KT11) Maintenance() bool   { return k.state.SR0&ktSR0Maint != 0 }

const (
	ktKPDR0 uint32 = 0772300
	ktKPAR0 uint32 = 0772340
	ktSR0   uint32 = 0777572
	ktSR1   uint32 = 0777574
	ktSR2   uint32 = 0777576
	ktUPDR0 uint32 = 0777600
	ktUPAR0 uint32 = 0777640
)

func ktBlockIndex(address, base uint32) (int, bool) {
	if address < base || address > base+14 || (address-base)&1 != 0 {
		return 0, false
	}
	return int((address - base) >> 1), true
}

func (k *KT11) Internal(address uint32) bool {
	if _, ok := ktBlockIndex(address, ktKPDR0); ok {
		return true
	}
	if _, ok := ktBlockIndex(address, ktKPAR0); ok {
		return true
	}
	if _, ok := ktBlockIndex(address, ktUPDR0); ok {
		return true
	}
	if _, ok := ktBlockIndex(address, ktUPAR0); ok {
		return true
	}
	return address == ktSR0 || address == ktSR1 || address == ktSR2
}

func (k *KT11) ReadInternal(address uint32) (uint16, bool) {
	s := &k.state
	if i, ok := ktBlockIndex(address, ktKPDR0); ok {
		return s.KPDR[i], true
	}
	if i, ok := ktBlockIndex(address, ktKPAR0); ok {
		return s.KPAR[i], true
	}
	if i, ok := ktBlockIndex(address, ktUPDR0); ok {
		return s.UPDR[i], true
	}
	if i, ok := ktBlockIndex(address, ktUPAR0); ok {
		return s.UPAR[i], true
	}
	switch address {
	case ktSR0:
		return s.SR0, true
	case ktSR1:
		return 0, true
	case ktSR2:
		return s.SR2, true
	}
	return 0, false
}

func (k *KT11) WriteInternal(address uint32, word uint16) bool {
	s := &k.state
	if i, ok := ktBlockIndex(address, ktKPDR0); ok {
		s.KPDR[i] = word
		return true
	}
	if i, ok := ktBlockIndex(address, ktKPAR0); ok {
		s.KPAR[i] = word & ktPARMask
		return true
	}
	if i, ok := ktBlockIndex(address, ktUPDR0); ok {
		s.UPDR[i] = word
		return true
	}
	if i, ok := ktBlockIndex(address, ktUPAR0); ok {
		s.UPAR[i] = word & ktPARMask
		return true
	}
	switch address {
	case ktSR0:
		s.SR0 = word & (ktSR0Abort | ktSR0Maint | ktSR0Enable)
		s.Frozen = s.SR0&ktSR0Abort != 0
		return true
	case ktSR1, ktSR2:
		return true
	}
	return false
}

type Translation struct {
	PA    uint32
	Abort bool
	Flags uint16
}

func modeFromPSW(psw uint16) Mode {
	switch (psw >> 14) & 3 {
	case 0:
		return ModeKernel
	case 3:
		return ModeUser
	default:
		return ModeIllegal
	}
}

func (k *KT11) Translate(va uint16, access Access, mode Mode, destination bool) Translation {
	s := &k.state
	managed := k.Enabled() || (k.Maintenance() && destination)
	if !managed {
		pa := barePhysical(va)
		s.LastVA, s.LastPA, s.LastAccess, s.LastMode = va, pa, access, mode
		s.Translations++
		return Translation{PA: pa}
	}

	page := uint16(va >> 13)
	bn := uint16((va & 0017777) >> 6)
	low := uint32(va & 0000077)
	var par, pdr uint16
	var flags uint16
	switch mode {
	case ModeKernel:
		par, pdr = s.KPAR[page], s.KPDR[page]
	case ModeUser:
		par, pdr = s.UPAR[page], s.UPDR[page]
	default:
		flags |= ktSR0NR
	}
	if mode == ModeKernel || mode == ModeUser {
		acf := pdr & ktPDRACF
		if acf == 0 || acf == 4 {
			flags |= ktSR0NR
		}
		plf := (pdr & ktPDRPLF) >> 8
		down := pdr&ktPDRED != 0
		if (!down && bn > plf) || (down && bn < plf) {
			flags |= ktSR0PL
		}
		if (access == AccessWrite || access == AccessModify) && acf == 2 {
			flags |= ktSR0RO
		}
	}
	pa := (uint32((par&ktPARMask)+bn) << 6) + low
	if flags != 0 {
		if !s.Frozen {
			control := s.SR0 & (ktSR0Maint | ktSR0Enable)
			context := uint16(mode)*0000040 + page*2
			s.SR0 = flags + control + context
			s.Frozen = true
		}
		s.LastVA, s.LastPA, s.LastAccess, s.LastMode = va, pa, access, mode
		s.Translations++
		s.Aborts++
		return Translation{PA: pa, Abort: true, Flags: flags}
	}
	if access == AccessWrite || access == AccessModify {
		if mode == ModeKernel {
			s.KPDR[page] = pdr | ktPDRW
		}
		if mode == ModeUser {
			s.UPDR[page] = pdr | ktPDRW
		}
	}
	if access == AccessFetch && !s.Frozen {
		s.SR2 = va
	}
	s.LastVA, s.LastPA, s.LastAccess, s.LastMode = va, pa, access, mode
	s.Translations++
	return Translation{PA: pa}
}
