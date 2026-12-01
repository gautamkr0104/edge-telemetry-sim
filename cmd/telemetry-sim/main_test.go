package main

import (
	"encoding/hex"
	"math/rand"
	"testing"

	"github.com/gautamkr0104/edge-telemetry-sim/pkg/frame"
)

func TestGenerateSampleDeterministic(t *testing.T) {
	r1 := rand.New(rand.NewSource(42))
	r2 := rand.New(rand.NewSource(42))

	s1 := generateSample(r1, 1)
	s2 := generateSample(r2, 1)
	if s1 != s2 {
		t.Fatalf("expected deterministic output for identical seed: %+v vs %+v", s1, s2)
	}

	raw, err := frame.Encode(s1)
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}
	if _, err := frame.Decode(raw[:]); err != nil {
		t.Fatalf("Decode failed: %v", err)
	}
}

func TestDecodeHexFrame(t *testing.T) {
	want := frame.Telemetry{Sequence: 9, TempCentiC: 2510, HumidityCenti: 5840, BatteryMV: 3910}
	raw, err := frame.Encode(want)
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	got, err := decodeHexFrame(" " + hex.EncodeToString(raw[:]) + "\n")
	if err != nil {
		t.Fatalf("decodeHexFrame failed: %v", err)
	}
	if got != want {
		t.Fatalf("decoded mismatch: got %+v, want %+v", got, want)
	}

	if _, err := decodeHexFrame("zzzz"); err == nil {
		t.Fatal("expected error for malformed hex input")
	}
}
