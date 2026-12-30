package stt

import (
	"encoding/binary"
	"errors"
)

// decodeWAV accepts the signed 16-bit PCM format produced by arecord.
// RIFF files can include padded metadata chunks between the format and audio.
func decodeWAV(wav []byte) ([]float32, error) {
	if len(wav) < 12 || string(wav[:4]) != "RIFF" || string(wav[8:12]) != "WAVE" {
		return nil, errors.New("expected a RIFF/WAVE recording")
	}
	le := binary.LittleEndian
	haveFormat := false
	for rest := wav[12:]; len(rest) >= 8; {
		tag := string(rest[:4])
		size := int64(le.Uint32(rest[4:8]))
		rest = rest[8:]
		if size > int64(len(rest)) {
			return nil, errors.New("truncated WAV chunk")
		}
		chunk := rest[:size]
		switch tag {
		case "fmt ":
			if len(chunk) < 16 || le.Uint16(chunk) != 1 || le.Uint16(chunk[2:]) != 1 ||
				le.Uint32(chunk[4:]) != 16000 || le.Uint16(chunk[12:]) != 2 || le.Uint16(chunk[14:]) != 16 {
				return nil, errors.New("TinyASR requires 16 kHz mono 16-bit PCM WAV")
			}
			haveFormat = true
		case "data":
			if !haveFormat || size == 0 || size%2 != 0 {
				return nil, errors.New("invalid PCM data chunk")
			}
			samples := make([]float32, len(chunk)/2)
			for i := range samples {
				samples[i] = float32(int16(le.Uint16(chunk[2*i:]))) / 32768
			}
			return samples, nil
		}
		padded := size + size%2
		if padded > int64(len(rest)) {
			break
		}
		rest = rest[padded:]
	}
	return nil, errors.New("missing WAV audio data")
}
