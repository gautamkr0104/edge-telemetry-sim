package main

import (
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"os"

	"github.com/gautamkr0104/edge-telemetry-sim/pkg/frame"
)

type jsonRecord struct {
	frame.Telemetry
	Hex string `json:"hex"`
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
	format := flag.String("format", "json", "output format: json or hex")
	flag.Parse()

	if *count <= 0 {
		fmt.Fprintln(os.Stderr, "--count must be > 0")
		os.Exit(2)
	}

	rng := rand.New(rand.NewSource(*seed))
	enc := json.NewEncoder(os.Stdout)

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

		switch *format {
		case "json":
			if err := enc.Encode(jsonRecord{
				Telemetry: sample,
				Hex:       hex.EncodeToString(raw[:]),
			}); err != nil {
				fmt.Fprintf(os.Stderr, "json error: %v\n", err)
				os.Exit(1)
			}
		case "hex":
			fmt.Println(hex.EncodeToString(raw[:]))
		default:
			fmt.Fprintf(os.Stderr, "unsupported format %q (expected json or hex)\n", *format)
			os.Exit(2)
		}
	}
}
