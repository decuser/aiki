package test

import "testing"

func TestCoverageScopeIsRepositoryPathPolicy(t *testing.T) {
	cases := map[string]string{
		"lib/string/string.ai":              "supported",
		"extra/samples/pipeline.ai":         "examples",
		"extra/examples/hello.ai":           "examples",
		"selfhost/evaluator.ai":             "auxiliary",
		"extra/profiling/03-list-append.ai": "auxiliary",
	}
	for path, want := range cases {
		if got := coverageScope(path); got != want {
			t.Fatalf("coverageScope(%q)=%q want %q", path, got, want)
		}
	}
}
