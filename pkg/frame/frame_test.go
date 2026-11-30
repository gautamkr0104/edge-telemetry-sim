package frame

import (
	"errors"
	"testing"
)

func TestEncodeDecodeRoundtrip(t *testing.T) {
	cases := []Telemetry{
		{Sequence: 1, TempCentiC: 2450, HumidityCenti: 6120, BatteryMV: 3820},
		{Sequence: 42, TempCentiC: -425, HumidityCenti: 0, BatteryMV: 3300},
		{Sequence: 65535, TempCentiC: 8500, HumidityCenti: 10000, BatteryMV: 4200},
	}

	for _, tc := range cases {
		raw, err := Encode(tc)
		if err != nil {
			t.Fatalf("Encode(%+v) unexpected error: %v", tc, err)
		}
		got, err := Decode(raw[:])
		if err != nil {
			t.Fatalf("Decode(%+v) unexpected error: %v", tc, err)
		}
		if got != tc {
			t.Fatalf("roundtrip mismatch: got %+v, want %+v", got, tc)
		}
	}
}

func TestDecodeErrors(t *testing.T) {
	valid, err := Encode(Telemetry{Sequence: 7, TempCentiC: 3000, HumidityCenti: 5500, BatteryMV: 3700})
	if err != nil {
		t.Fatalf("setup encode failed: %v", err)
	}

	t.Run("short frame", func(t *testing.T) {
		if _, err := Decode(valid[:8]); !errors.Is(err, ErrInvalidLength) {
			t.Fatalf("expected ErrInvalidLength, got %v", err)
		}
	})

	t.Run("bad magic", func(t *testing.T) {
		bad := valid
		bad[0] = 0x00
		if _, err := Decode(bad[:]); !errors.Is(err, ErrInvalidMagic) {
			t.Fatalf("expected ErrInvalidMagic, got %v", err)
		}
	})

	t.Run("corrupted CRC", func(t *testing.T) {
		corrupt := valid
		corrupt[11] ^= 0xFF
		if _, err := Decode(corrupt[:]); !errors.Is(err, ErrCRCMismatch) {
			t.Fatalf("expected ErrCRCMismatch, got %v", err)
		}
	})

	t.Run("humidity out of bounds", func(t *testing.T) {
		if _, err := Encode(Telemetry{HumidityCenti: 10001}); !errors.Is(err, ErrInvalidHumidity) {
			t.Fatalf("expected ErrInvalidHumidity, got %v", err)
		}
	})
}
