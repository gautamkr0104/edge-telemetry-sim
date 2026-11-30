package frame

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	FrameSize = 12
	MagicByte0 byte = 0x4B // 'K'
	MagicByte1 byte = 0x44 // 'D'
)

var (
	ErrInvalidLength   = errors.New("frame: expected 12 bytes")
	ErrInvalidMagic    = errors.New("frame: invalid magic header")
	ErrCRCMismatch     = errors.New("frame: CRC-16 checksum mismatch")
	ErrInvalidHumidity = errors.New("frame: humidity must be between 0 and 10000 centi-percent")
)

// Telemetry represents one deterministic edge-sensor payload.
type Telemetry struct {
	Sequence     uint16 `json:"sequence"`
	TempCentiC   int16  `json:"temp_centi_c"`
	HumidityCenti uint16 `json:"humidity_centi_pct"`
	BatteryMV    uint16 `json:"battery_mv"`
}

// CRC16CCITT computes standard CRC-16/CCITT-FALSE (poly 0x1021, init 0xFFFF).
func CRC16CCITT(data []byte) uint16 {
	var crc uint16 = 0xFFFF
	for _, b := range data {
		crc ^= uint16(b) << 8
		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

// Encode packs a Telemetry reading into a 12-byte big-endian frame with CRC-16.
func Encode(t Telemetry) ([FrameSize]byte, error) {
	var buf [FrameSize]byte
	if t.HumidityCenti > 10000 {
		return buf, ErrInvalidHumidity
	}
	buf[0] = MagicByte0
	buf[1] = MagicByte1
	binary.BigEndian.PutUint16(buf[2:4], t.Sequence)
	binary.BigEndian.PutUint16(buf[4:6], uint16(t.TempCentiC))
	binary.BigEndian.PutUint16(buf[6:8], t.HumidityCenti)
	binary.BigEndian.PutUint16(buf[8:10], t.BatteryMV)

	crc := CRC16CCITT(buf[:10])
	binary.BigEndian.PutUint16(buf[10:12], crc)
	return buf, nil
}

// Decode validates magic bytes, frame length, humidity range, and CRC-16 checksum.
func Decode(raw []byte) (Telemetry, error) {
	var out Telemetry
	if len(raw) != FrameSize {
		return out, fmt.Errorf("%w: got %d", ErrInvalidLength, len(raw))
	}
	if raw[0] != MagicByte0 || raw[1] != MagicByte1 {
		return out, ErrInvalidMagic
	}
	expected := CRC16CCITT(raw[:10])
	actual := binary.BigEndian.Uint16(raw[10:12])
	if expected != actual {
		return out, fmt.Errorf("%w: expected 0x%04X got 0x%04X", ErrCRCMismatch, expected, actual)
	}
	out = Telemetry{
		Sequence:      binary.BigEndian.Uint16(raw[2:4]),
		TempCentiC:    int16(binary.BigEndian.Uint16(raw[4:6])),
		HumidityCenti: binary.BigEndian.Uint16(raw[6:8]),
		BatteryMV:     binary.BigEndian.Uint16(raw[8:10]),
	}
	if out.HumidityCenti > 10000 {
		return Telemetry{}, ErrInvalidHumidity
	}
	return out, nil
}
