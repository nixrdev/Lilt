package stt

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func testWAV() []byte {
	b := []byte("RIFF\x00\x00\x00\x00WAVEJUNK\x01\x00\x00\x00x\x00fmt \x10\x00\x00\x00")
	b = binary.LittleEndian.AppendUint16(b, 1) // PCM
	b = binary.LittleEndian.AppendUint16(b, 1) // mono
	b = binary.LittleEndian.AppendUint32(b, 16000)
	b = binary.LittleEndian.AppendUint32(b, 32000)
	b = binary.LittleEndian.AppendUint16(b, 2)
	b = binary.LittleEndian.AppendUint16(b, 16)
	b = append(b, []byte("data\x04\x00\x00\x00\x00\x80\x00\x40")...)
	binary.LittleEndian.PutUint32(b[4:], uint32(len(b)-8))
	return b
}

func TestDecodeWAV(t *testing.T) {
	b := testWAV()
	pcm, err := decodeWAV(b)
	if err != nil || len(pcm) != 2 || pcm[0] != -1 || pcm[1] != 0.5 {
		t.Fatalf("got PCM %v, error %v", pcm, err)
	}
	for i := 0; i < len(b); i++ {
		if _, err := decodeWAV(b[:i]); err == nil {
			t.Fatalf("accepted truncated WAV of %d bytes", i)
		}
	}
	binary.LittleEndian.PutUint32(b[34:], 48000)
	if _, err := decodeWAV(b); err == nil {
		t.Error("accepted a 48 kHz WAV")
	}
}

func TestTranscribeDrainsDecoder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dictation.wav")
	if err := os.WriteFile(path, testWAV(), 0600); err != nil {
		t.Fatal(err)
	}
	pieces := []string{`[{"text":"Open"}]`, `[{"text":"Spotify"},{"text":".","join":true}]`, ""}
	finished, freed := false, false
	model := &TinyASR{
		model: 1,
		newFile: func(_ uintptr, lang string, _ uint32, _ []byte, _ uintptr) uintptr {
			if lang != "en" {
				t.Errorf("language = %q", lang)
			}
			return 2
		},
		push: func(_ uintptr, samples []float32, n uintptr) {
			if n != 2 || samples[1] != 0.5 {
				t.Errorf("wrong PCM: %v", samples)
			}
		},
		finish: func(uintptr) { finished = true },
		next: func(uintptr) string {
			if !finished {
				t.Fatal("requested words before finish")
			}
			result := pieces[0]
			pieces = pieces[1:]
			return result
		},
		freeFile: func(uintptr) { freed = true },
	}
	got, err := model.Transcribe(path)
	if err != nil || got != "Open Spotify." || !freed {
		t.Fatalf("got %q, error %v, freed %v", got, err, freed)
	}
}
