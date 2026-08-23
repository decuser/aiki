package substrate

import (
	"aiki/engine/semantics/value"
	"testing"
)

func smListV(xs ...value.Value) value.Value { return &value.List{Elements: xs} }

func smProgramValue(t *testing.T, emitCap int64) value.Value {
	t.Helper()
	transitions := smListV(
		smListV(num(0), num(1), num(-1), num(0), num(1), smListV(smListV(num(1), num(0), num(1))), num(10), num(0)),
		smListV(num(1), num(1), num(-1), num(0), num(0), smListV(smListV(num(1), num(0), num(1))), num(11), num(0)),
	)
	p := halStateMachineCompile([]value.Value{num(2), num(1), num(0), num(emitCap), transitions}, nil)
	if value.IsFault(p) {
		t.Fatal(p.Inspect())
	}
	return p
}

func TestStateMachineIntrinsicStepAndBoundedEmit(t *testing.T) {
	p := smProgramValue(t, 2)
	m := halStateMachineNew([]value.Value{p, smListV(num(0))}, nil)
	if value.IsFault(m) {
		t.Fatal(m.Inspect())
	}
	if got := halStateMachineRun([]value.Value{m, num(1), num(5)}, nil); value.IsFault(got) {
		t.Fatal(got.Inspect())
	}
	if got := halStateMachineState([]value.Value{m}, nil).(*value.Number).Int64Value(); got != 1 {
		t.Fatalf("state=%d", got)
	}
	if got := halStateMachineSlot([]value.Value{m, num(0)}, nil).(*value.Number).Int64Value(); got != 5 {
		t.Fatalf("slot=%d", got)
	}
	if got := halStateMachineDropped([]value.Value{m}, nil).(*value.Number).Int64Value(); got != 3 {
		t.Fatalf("dropped=%d", got)
	}
	out := halStateMachineOutputs([]value.Value{m}, nil).(*value.List)
	if len(out.Elements) != 2 {
		t.Fatalf("outputs=%d", len(out.Elements))
	}
}

func TestStateMachineIntrinsicGuardAndWrap(t *testing.T) {
	transitions := smListV(smListV(num(0), num(7), num(0), num(65535), num(1), smListV(smListV(num(1), num(0), num(1))), num(-1), num(-1)))
	p := halStateMachineCompile([]value.Value{num(2), num(1), num(0), num(0), transitions}, nil)
	if value.IsFault(p) {
		t.Fatal(p.Inspect())
	}
	m := halStateMachineNew([]value.Value{p, smListV(num(65535))}, nil)
	if value.IsFault(m) {
		t.Fatal(m.Inspect())
	}
	if got := halStateMachineStep([]value.Value{m, num(7)}, nil); value.IsFault(got) {
		t.Fatal(got.Inspect())
	}
	if got := halStateMachineSlot([]value.Value{m, num(0)}, nil).(*value.Number).Int64Value(); got != 0 {
		t.Fatalf("wrap=%d", got)
	}
}

func TestStateMachineIntrinsicRejectsInvalidProgram(t *testing.T) {
	bad := smListV(smListV(num(0), num(1), num(-1), num(0), num(2), smListV(), num(-1), num(-1)))
	if _, ok := halStateMachineCompile([]value.Value{num(2), num(1), num(0), num(0), bad}, nil).(*value.Fault); !ok {
		t.Fatal("invalid next state admitted")
	}
}

func TestStateMachineIntrinsicMaskedGuardBoundWordLoadAndRunUntil(t *testing.T) {
	backing := &value.FixedStore{Kind: "word", Words: make([]uint16, 4)}
	backing.FixedSet(2, 0x1234)
	ops := smListV(
		smListV(num(7), num(1), num(1), num(0)), // slot1 >>= 1
		smListV(num(8), num(2), num(0), num(1)), // slot2 <- binding0[slot1]
		smListV(num(3), num(2), num(255), num(0)),
		smListV(num(4), num(2), num(256), num(0)),
	)
	transitions := smListV(
		smListV(num(0), num(1), num(0), num(240), num(160), num(1), ops, num(-1), num(-1)),
		smListV(num(1), num(1), num(-1), num(0), num(0), num(2), smListV(), num(-1), num(-1)),
	)
	p := halStateMachineCompile([]value.Value{num(3), num(3), num(0), num(0), transitions}, nil)
	if value.IsFault(p) {
		t.Fatal(p.Inspect())
	}
	m := halStateMachineNew([]value.Value{p, smListV(num(175), num(4), num(0)), smListV(backing)}, nil)
	if value.IsFault(m) {
		t.Fatal(m.Inspect())
	}
	got := halStateMachineRunUntil([]value.Value{m, num(1), num(10), num(2)}, nil)
	if value.IsFault(got) {
		t.Fatal(got.Inspect())
	}
	if steps := got.(*value.Number).Int64Value(); steps != 2 {
		t.Fatalf("steps=%d", steps)
	}
	if st := halStateMachineState([]value.Value{m}, nil).(*value.Number).Int64Value(); st != 2 {
		t.Fatalf("state=%d", st)
	}
	if v := halStateMachineSlot([]value.Value{m, num(2)}, nil).(*value.Number).Int64Value(); v != 0x134 {
		t.Fatalf("loaded/transformed slot=%#x", v)
	}
}
