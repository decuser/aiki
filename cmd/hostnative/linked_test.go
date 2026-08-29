package hostnative

import (
	"testing"

	"aiki/engine/runtime/hostnative"
)

func TestBundledExperimentRealizationIsRegistered(t *testing.T) {
	if _, err := hostnative.Resolve("pdp11/005", "cpu_run"); err != nil {
		t.Fatalf("host-native implementation not linked: %v", err)
	}
}
