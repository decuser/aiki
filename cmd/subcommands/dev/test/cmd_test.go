package test

import "testing"

func TestCoverageScopeIsRepositoryPathPolicy(t *testing.T) {
	cases := map[string]string{
		"lib/string/string.ai":                           "supported",
		"experiments/005-pdp11-40/experiment/machine.ai": "experiments",
		"extra/samples/pipeline.ai":                      "examples",
		"extra/examples/hello.ai":                        "examples",
		"selfhost/evaluator.ai":                          "auxiliary",
		"extra/profiling/03-list-append.ai":              "auxiliary",
	}
	for path, want := range cases {
		if got := coverageScope(path); got != want {
			t.Fatalf("coverageScope(%q)=%q want %q", path, got, want)
		}
	}
}

func TestExperimentNameIsRepositoryPathPolicy(t *testing.T) {
	if got := experimentName("experiments/005-pdp11-40/experiment/machine.ai"); got != "005-pdp11-40" {
		t.Fatalf("experimentName=%q want 005-pdp11-40", got)
	}
	if got := experimentName("lib/string/string.ai"); got != "" {
		t.Fatalf("non-experiment name=%q want empty", got)
	}
}
