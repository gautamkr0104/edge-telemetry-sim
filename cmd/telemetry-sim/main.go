package main

import (
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"strings"

	"github.com/gautamkr0104/edge-telemetry-sim/pkg/frame"
)

type jsonRecord struct {
	frame.Telemetry
	Hex string `json:"hex"`
}

func decodeHexFrame(hexInput string) (frame.Telemetry, error) {
	raw, err := hex.DecodeString(strings.TrimSpace(hexInput))
	if err != nil {
		return frame.Telemetry{}, fmt.Errorf("invalid hex payload: %w", err)
	}
	return frame.Decode(raw)
}

func generateSample(rng *rand.Rand, seq uint16) frame.Telemetry {
	return frame.Telemetry{
		Sequence:      seq,
		TempCentiC:    int16(1800 + rng.Intn(1800)),
		HumidityCenti: uint16(3500 + rng.Intn(5500)),
		BatteryMV:     uint16(3300 + rng.Intn(900)),
	}
}

func main() {
	count := flag.Int("count", 5, "number of frames to generate")
	seed := flag.Int64("seed", 42, "deterministic PRNG seed")
	format := flag.String("format", "json", "output format: json, csv, or hex")
	corruptCRC := flag.Bool("corrupt-crc", false, "flip last CRC byte to simulate corrupted firmware frames")
	decodeHex := flag.String("decode", "", "hex-encoded 12-byte frame to decode and verify")
	flag.Parse()

	if *decodeHex != "" {
		decoded, err := decodeHexFrame(*decodeHex)
		if err != nil {
			fmt.Fprintf(os.Stderr, "decode error: %v\n", err)
			os.Exit(1)
		}
		if err := json.NewEncoder(os.Stdout).Encode(decoded); err != nil {
			fmt.Fprintf(os.Stderr, "json error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *count <= 0 {
		fmt.Fprintln(os.Stderr, "--count must be > 0")
		os.Exit(2)
	}

	rng := rand.New(rand.NewSource(*seed))
	enc := json.NewEncoder(os.Stdout)

	if *format == "csv" {
		fmt.Println("sequence,temp_centi_c,humidity_centi_pct,battery_mv,hex")
	}

	for i := 0; i < *count; i++ {
		sample := generateSample(rng, uint16(i+1))
		raw, err := frame.Encode(sample)
		if err != nil {
			fmt.Fprintf(os.Stderr, "encode error: %v\n", err)
			os.Exit(1)
		}
		if _, err := frame.Decode(raw[:]); err != nil {
			fmt.Fprintf(os.Stderr, "self-verify error: %v\n", err)
			os.Exit(1)
		}
		if *corruptCRC {
			raw[frame.FrameSize-1] ^= 0xFF
		}

		hexStr := hex.EncodeToString(raw[:])
		switch *format {
		case "json":
			if err := enc.Encode(jsonRecord{
				Telemetry: sample,
				Hex:       hexStr,
			}); err != nil {
				fmt.Fprintf(os.Stderr, "json error: %v\n", err)
				os.Exit(1)
			}
		case "csv":
			fmt.Printf("%d,%d,%d,%d,%s\n", sample.Sequence, sample.TempCentiC, sample.HumidityCenti, sample.BatteryMV, hexStr)
		case "hex":
			fmt.Println(hexStr)
		default:
			fmt.Fprintf(os.Stderr, "unsupported format %q (expected json, csv, or hex)\n", *format)
			os.Exit(2)
		}
	}
}
