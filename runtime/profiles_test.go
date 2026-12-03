package runtimekit

import (
	"context"
	"errors"
	"testing"
)

func TestProfiles(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range Profiles() {
		if p.ID == "" || p.Lightweight == "" || seen[p.ID] {
			t.Fatal(p)
		}
		seen[p.ID] = true
		if p.Probe != "" {
			if _, ok := fixedFixture(p.Probe); !ok {
				t.Fatal(p)
			}
		}
	}
	if len(seen) != 19 {
		t.Fatal(len(seen))
	}
	if p, _ := Lookup("javascript"); p.Probe != "quickjs" {
		t.Fatal(p)
	}
	if _, ok := Lookup("unknown"); ok {
		t.Fatal("unknown profile")
	}
}
func TestProbeRejectUnknown(t *testing.T) {
	if _, e := Probe(context.Background(), "arbitrary-command"); e == nil {
		t.Fatal("unknown probe accepted")
	}
}
func TestProbeMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, e := Probe(context.Background(), "python"); !errors.Is(e, ErrMissing) {
		t.Fatal(e)
	}
}
func TestOutputCap(t *testing.T) {
	var b cappedBuffer
	data := make([]byte, outputLimit+5)
	n, e := b.Write(data)
	if n != len(data) || e != nil || !b.overflow || b.b.Len() != outputLimit {
		t.Fatal(n, e, b.b.Len())
	}
}
