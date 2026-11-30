# edge-telemetry-sim

Deterministic edge-AI & microcontroller sensor telemetry frame encoder, CRC-16/CCITT validator, and simulator CLI written in Go.

## Binary Frame Layout (12 bytes)

| Offset | Size | Field | Unit / Format |
| :--- | :--- | :--- | :--- |
| 0 | 2 | Magic (`0x4B 0x44`) | Header bytes |
| 2 | 2 | Sequence | Big-endian `uint16` |
| 4 | 2 | Temperature | `int16` (0.01 °C) |
| 6 | 2 | Humidity | `uint16` (0.01 %RH) |
| 8 | 2 | Battery | `uint16` (mV) |
| 10 | 2 | CRC-16/CCITT | Big-endian `uint16` over bytes `[0..9]` |

## Usage

```bash
go run ./cmd/telemetry-sim --count 5 --seed 42 --format json
go test ./...
```
