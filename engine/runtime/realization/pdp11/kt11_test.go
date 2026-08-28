package pdp11

import "testing"

func TestKT11DisabledProjectionAndAccounting(t *testing.T) {
	k := NewKT11(KT11State{})
	got := k.Translate(0160000, AccessFetch, ModeKernel, false)
	if got.Abort || got.PA != 0760000 {
		t.Fatalf("translation = %+v", got)
	}
	s := k.State()
	if s.Translations != 1 || s.LastVA != 0160000 || s.LastPA != 0760000 || s.SR2 != 0 {
		t.Fatalf("state = %+v", s)
	}
}

func TestKT11EnabledTranslationWriteBitAndSR2(t *testing.T) {
	var s KT11State
	s.SR0 = ktSR0Enable
	s.KPAR[0] = 0000200
	s.KPDR[0] = 0077406 // full upward page, RW access
	k := NewKT11(s)
	f := k.Translate(001234, AccessFetch, ModeKernel, false)
	if f.Abort || f.PA != (uint32(0000200)<<6)+001234 {
		t.Fatalf("fetch = %+v", f)
	}
	if k.State().SR2 != 001234 {
		t.Fatalf("sr2 = %06o", k.State().SR2)
	}
	w := k.Translate(001236, AccessWrite, ModeKernel, false)
	if w.Abort || k.State().KPDR[0]&ktPDRW == 0 {
		t.Fatalf("write=%+v state=%+v", w, k.State())
	}
}

func TestKT11AbortFreezesHardwareContext(t *testing.T) {
	var s KT11State
	s.SR0 = ktSR0Enable
	s.KPDR[0] = 0 // nonresident
	k := NewKT11(s)
	got := k.Translate(000100, AccessRead, ModeKernel, false)
	if !got.Abort || got.Flags&ktSR0NR == 0 {
		t.Fatalf("abort = %+v", got)
	}
	first := k.State()
	if !first.Frozen || first.Aborts != 1 || first.SR0&ktSR0NR == 0 {
		t.Fatalf("state=%+v", first)
	}
	_ = k.Translate(020100, AccessRead, ModeKernel, false)
	second := k.State()
	if second.SR0 != first.SR0 || second.Aborts != 2 {
		t.Fatalf("frozen changed sr0 first=%06o second=%06o", first.SR0, second.SR0)
	}
}

func TestKT11InternalRegisterSurface(t *testing.T) {
	k := NewKT11(KT11State{})
	if !k.WriteInternal(ktKPAR0+4, 0177777) {
		t.Fatal("KPAR write rejected")
	}
	if got, ok := k.ReadInternal(ktKPAR0 + 4); !ok || got != ktPARMask {
		t.Fatalf("KPAR = %06o ok=%v", got, ok)
	}
	if !k.WriteInternal(ktKPDR0+2, 0123456) {
		t.Fatal("KPDR write rejected")
	}
	if got, _ := k.ReadInternal(ktKPDR0 + 2); got != 0123456 {
		t.Fatalf("KPDR = %06o", got)
	}
	if !k.WriteInternal(ktSR0, ktSR0NR|ktSR0Maint|ktSR0Enable) {
		t.Fatal("SR0 write rejected")
	}
	s := k.State()
	if s.SR0 != ktSR0NR|ktSR0Maint|ktSR0Enable || !s.Frozen {
		t.Fatalf("SR0 state = %+v", s)
	}
	before := s.SR2
	if !k.WriteInternal(ktSR2, 077777) || k.State().SR2 != before {
		t.Fatal("SR2 must be read-only")
	}
}
