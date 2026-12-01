package frame

import (
	"errors"
	"testing"
)

func TestBatchRoundtrip(t *testing.T) {
	want := []Telemetry{
		{Sequence: 1, TempCentiC: 2210, HumidityCenti: 5100, BatteryMV: 3800},
		{Sequence: 2, TempCentiC: 2345, HumidityCenti: 5320, BatteryMV: 3790},
		{Sequence: 3, TempCentiC: 2400, HumidityCenti: 5400, BatteryMV: 3785},
	}

	raw, err := EncodeBatch(want)
	if err != nil {
		t.Fatalf("EncodeBatch failed: %v", err)
	}
	if len(raw) != len(want)*FrameSize {
		t.Fatalf("expected %d bytes, got %d", len(want)*FrameSize, len(raw))
	}

	got, err := DecodeBatch(raw)
	if err != nil {
		t.Fatalf("DecodeBatch failed: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("expected %d frames, got %d", len(want), len(got))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("frame %d mismatch: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestDecodeBatchErrors(t *testing.T) {
	if _, err := DecodeBatch([]byte{0x4B, 0x44, 0x00}); !errors.Is(err, ErrInvalidLength) {
		t.Fatalf("expected ErrInvalidLength for truncated stream, got %v", err)
	}

	raw, err := EncodeBatch([]Telemetry{{Sequence: 1, TempCentiC: 2000, HumidityCenti: 4000, BatteryMV: 3600}})
	if err != nil {
		t.Fatalf("setup EncodeBatch failed: %v", err)
	}
	raw[11] ^= 0x01
	if _, err := DecodeBatch(raw); !errors.Is(err, ErrCRCMismatch) {
		t.Fatalf("expected ErrCRCMismatch for corrupted batch frame, got %v", err)
	}
}
