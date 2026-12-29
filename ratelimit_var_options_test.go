package goflags

import (
	"sync"
	"testing"
)

// Two flag sets can be built at the same time - two tools linked into one
// binary, or two tests in one package. Building a rate-limit flag used to
// register the map in a package-level map keyed by its pointer, written without
// a lock and never deleted from: the race detector reported a write/write race
// on that map, and every map ever registered stayed reachable for the life of
// the process.
//
// This test is the proof, and it only fails under -race, because the defect is
// a race rather than a wrong value: `go test -race -run
// TestRateLimitMapVarIsSafeToBuildConcurrently`.
func TestRateLimitMapVarIsSafeToBuildConcurrently(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var field RateLimitMap
			flagSet := NewFlagSet()
			flagSet.RateLimitMapVar(&field, "rate-limit", nil, "maximum number of requests per second", StringSliceOptions)
		}()
	}
	wg.Wait()
}

// The options a rate-limit flag was declared with belong to that flag's map, so
// two flags that tokenize differently keep their own rules.
func TestRateLimitMapKeepsItsOwnOptions(t *testing.T) {
	var perSecond, commaSeparated RateLimitMap

	first := NewFlagSet()
	first.RateLimitMapVar(&perSecond, "rate-limit", nil, "one limit per value", StringSliceOptions)
	second := NewFlagSet()
	second.RateLimitMapVar(&commaSeparated, "rate-limit", nil, "a comma separated list of limits", CommaSeparatedStringSliceOptions)

	if err := first.CommandLine.Parse([]string{"-rate-limit", "scanme.sh=10/s"}); err != nil {
		t.Fatalf("could not parse the first flag set: %s", err)
	}
	if err := second.CommandLine.Parse([]string{"-rate-limit", "scanme.sh=10/s,hackertarget=2/m"}); err != nil {
		t.Fatalf("could not parse the second flag set: %s", err)
	}

	if got := len(perSecond.AsMap()); got != 1 {
		t.Errorf("the single-value flag parsed %d limits, want 1: %v", got, perSecond.AsMap())
	}
	if got := len(commaSeparated.AsMap()); got != 2 {
		t.Errorf("the comma-separated flag parsed %d limits, want 2: %v", got, commaSeparated.AsMap())
	}
}
