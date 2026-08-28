package substrate

import (
	"aiki/engine/semantics/value"
	"testing"
)

func TestPDP11005BusSyncUsesPowerLineSlotsNotAttachments(t *testing.T) {
	bus := halPDP11BusNew(nil, nil)
	if _, ok := bus.(*value.Fault); ok {
		t.Fatalf("bus_new fault: %v", bus)
	}
	status := &value.List{Shape: "unibus_status", Elements: []value.Value{
		&value.Symbol{Val: "idle"}, // phase
		&value.Symbol{Val: "none"}, // master
		&value.Symbol{Val: "none"}, // cycle
		value.NewNumber(0, 1),      // address
		value.NewNumber(0, 1),      // data
		&value.Boolean{Val: false}, // MSYN
		&value.Boolean{Val: false}, // SSYN
		&value.Symbol{Val: "none"}, // pause master
		&value.List{Shape: "unibus_counts", Elements: []value.Value{
			value.NewNumber(0, 1), value.NewNumber(0, 1), value.NewNumber(0, 1), value.NewNumber(0, 1), value.NewNumber(0, 1),
		}},
		&value.Symbol{Val: "idle"}, // arbitration phase
		&value.List{},              // pending
		&value.Symbol{Val: "none"}, // grantee
		value.NewNumber(0, 1),      // level
		&value.Symbol{Val: "none"}, // last grant
		&value.Boolean{Val: true},  // INIT
		&value.Boolean{Val: false}, // AC LO
		&value.Boolean{Val: true},  // DC LO
		&value.List{},              // attachments -- must not be read as DC LO
	}}

	if got := halPDP11BusSyncState([]value.Value{bus, status}, nil); got != value.TRUE {
		t.Fatalf("bus_sync_state = %v", got)
	}
	state := halPDP11BusState([]value.Value{bus}, nil)
	l, ok := state.(*value.List)
	if !ok || l.Shape != "pdp11_bus_state" {
		t.Fatalf("bus_state = %#v", state)
	}
	lines := l.Elements[0].(*value.Number).Int64Value()
	if lines&(1<<53) == 0 {
		t.Fatal("INIT did not synchronize")
	}
	if lines&(1<<54) != 0 {
		t.Fatal("AC LO synchronized from wrong slot")
	}
	if lines&(1<<55) == 0 {
		t.Fatal("DC LO did not synchronize")
	}
}
