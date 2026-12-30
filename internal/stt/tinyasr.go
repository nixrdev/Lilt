package stt

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/ebitengine/purego"
)

// TinyASR owns the resident model. Each recording gets a fresh file decoder.
type TinyASR struct {
	mu       sync.Mutex
	library  uintptr
	model    uintptr
	free     func(uintptr)
	newFile  func(uintptr, string, uint32, []byte, uintptr) uintptr
	push     func(uintptr, []float32, uintptr)
	finish   func(uintptr)
	next     func(uintptr) string
	freeFile func(uintptr)
}

// Open loads the local runtime and English recognizer installed by setup-tinyasr.sh.
func Open() (*TinyASR, error) {
	dir := os.Getenv("LILT_TINYASR_DIR")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		dir = filepath.Join(home, ".local", "share", "lilt", "tinyasr")
	}
	modelPath := os.Getenv("LILT_MODEL")
	if modelPath == "" {
		modelPath = filepath.Join(dir, "en-ru-uk.tzf")
	}
	library, err := purego.Dlopen(filepath.Join(dir, "libtinyasr.so"), purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil, fmt.Errorf("load TinyASR (run bash scripts/setup-tinyasr.sh): %w", err)
	}
	t := &TinyASR{library: library}
	var version func() uint32
	var load func(string, string, []byte, uintptr) uintptr
	for name, fn := range map[string]any{
		"tinyasr_version":     &version,
		"tinyasr_load_file":   &load,
		"tinyasr_free":        &t.free,
		"tinyasr_file_new":    &t.newFile,
		"tinyasr_file_push":   &t.push,
		"tinyasr_file_finish": &t.finish,
		"tinyasr_file_next":   &t.next,
		"tinyasr_file_free":   &t.freeFile,
	} {
		sym, err := purego.Dlsym(library, name)
		if err != nil {
			t.Close()
			return nil, fmt.Errorf("resolve %s: %w", name, err)
		}
		purego.RegisterFunc(fn, sym)
	}
	if v := version(); v != 10 {
		t.Close()
		return nil, fmt.Errorf("unsupported TinyASR API version %d (need 10)", v)
	}
	msg := make([]byte, 512)
	t.model = load(modelPath, filepath.Join(dir, "silero_vad.onnx"), msg, uintptr(len(msg)))
	if t.model == 0 {
		t.Close()
		return nil, fmt.Errorf("load TinyASR models from %s: %s", modelPath, bytes.TrimRight(msg, "\x00"))
	}
	return t, nil
}

func (t *TinyASR) Close() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.model != 0 {
		t.free(t.model)
		t.model = 0
	}
	if t.library != 0 {
		purego.Dlclose(t.library)
		t.library = 0
	}
}

func (t *TinyASR) Transcribe(wavPath string) (string, error) {
	audio, err := os.ReadFile(wavPath)
	if err != nil {
		return "", err
	}
	samples, err := decodeWAV(audio)
	if err != nil {
		return "", err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.model == 0 {
		return "", errors.New("TinyASR is closed")
	}
	msg := make([]byte, 512)
	file := t.newFile(t.model, "en", 0, msg, uintptr(len(msg)))
	if file == 0 {
		return "", fmt.Errorf("create English decoder: %s", bytes.TrimRight(msg, "\x00"))
	}
	defer t.freeFile(file)

	t.push(file, samples, uintptr(len(samples)))
	t.finish(file)
	var transcript strings.Builder
	for {
		piece := t.next(file)
		if piece == "" {
			break
		}
		var words []struct {
			Text string
			Join bool
		}
		if err := json.Unmarshal([]byte(piece), &words); err != nil {
			return "", fmt.Errorf("decode TinyASR words: %w", err)
		}
		for _, word := range words {
			if transcript.Len() > 0 && !word.Join {
				transcript.WriteByte(' ')
			}
			transcript.WriteString(word.Text)
		}
	}
	return strings.TrimSpace(transcript.String()), nil
}
