package frame

import "fmt"

// EncodeBatch serializes a slice of Telemetry frames into contiguous 12-byte blocks.
func EncodeBatch(items []Telemetry) ([]byte, error) {
	out := make([]byte, 0, len(items)*FrameSize)
	for i, item := range items {
		encoded, err := Encode(item)
		if err != nil {
			return nil, fmt.Errorf("batch item %d: %w", i, err)
		}
		out = append(out, encoded[:]...)
	}
	return out, nil
}

// DecodeBatch parses contiguous 12-byte frames from a raw byte stream.
func DecodeBatch(stream []byte) ([]Telemetry, error) {
	if len(stream)%FrameSize != 0 {
		return nil, fmt.Errorf("%w: stream length %d is not a multiple of %d", ErrInvalidLength, len(stream), FrameSize)
	}
	count := len(stream) / FrameSize
	items := make([]Telemetry, 0, count)
	for i := 0; i < count; i++ {
		start := i * FrameSize
		decoded, err := Decode(stream[start : start+FrameSize])
		if err != nil {
			return nil, fmt.Errorf("frame %d: %w", i, err)
		}
		items = append(items, decoded)
	}
	return items, nil
}
