package hotkey

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// inputEvent mirrors the Linux kernel input_event struct (24 bytes on 64-bit).
// Defined in /usr/include/linux/input.h
type inputEvent struct {
	Sec   uint64 // timeval seconds
	Usec  uint64 // timeval microseconds
	Type  uint16 // EV_KEY = 1
	Code  uint16 // key code e.g. KEY_V = 47
	Value int32  // 0=release, 1=press, 2=repeat
}

// Key codes from linux/input-event-codes.h
const (
	evKey      = 1 // event type: key
	keyPress   = 1 // value: key pressed
	keyRelease = 0 // value: key released

	keyLeftAlt   = 56
	keyRightAlt  = 100
	keyLeftCtrl  = 29
	keyRightCtrl = 97

	// Current hotkey: Ctrl + Alt (hold both to activate, release either to stop).
	// To change to a different modifier chord or add a trigger key,
	// edit handleEvent below.
)

// Hold closes when the Ctrl+Alt chord is released.
type Hold <-chan struct{}

// Listen tracks one physical keyboard. Reopening a disconnected device starts
// with fresh modifier state and lets auto-detection pick up a new event number.
func Listen(ctx context.Context, device string, holds chan<- Hold) error {
	var connected bool
	for ctx.Err() == nil {
		path := device
		var err error
		if path == "" {
			path, err = detectKeyboard()
		}
		if err == nil {
			var f *os.File
			f, err = os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
			if err == nil {
				connected = true
				log.Printf("[hotkey] Listening on %s (Ctrl+Alt to dictate)", path)
				// Opening evdev nonblocking lets Close interrupt Go's pollable read.
				stop := context.AfterFunc(ctx, func() { f.Close() })
				err = readEvents(f, holds)
				stop()
				f.Close()
			}
		}
		if ctx.Err() != nil {
			break
		}
		if errors.Is(err, os.ErrPermission) {
			return fmt.Errorf("%w (the running session needs read access; check id -nG for input)", err)
		}
		if !connected {
			return err
		}
		log.Printf("[hotkey] %v; reconnecting in 2s", err)
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
		}
	}
	return nil
}

type chord struct {
	keys    map[uint16]bool
	release chan struct{}
}

func readEvents(f *os.File, holds chan<- Hold) error {
	c := chord{keys: make(map[uint16]bool)}
	defer c.stop()
	for {
		var ev inputEvent
		if err := binary.Read(f, binary.LittleEndian, &ev); err != nil {
			return err
		}
		if ev.Type == evKey {
			c.handleEvent(ev.Code, ev.Value, holds)
		}
	}
}

func (c *chord) stop() {
	if c.release != nil {
		close(c.release)
		c.release = nil
	}
}

func (c *chord) handleEvent(code uint16, value int32, holds chan<- Hold) {
	switch code {
	case keyLeftAlt, keyRightAlt, keyLeftCtrl, keyRightCtrl:
	default:
		return
	}
	if value != keyPress && value != keyRelease {
		return
	}
	c.keys[code] = value == keyPress
	if !(c.keys[keyLeftCtrl] || c.keys[keyRightCtrl]) || !(c.keys[keyLeftAlt] || c.keys[keyRightAlt]) {
		c.stop()
		return
	}
	if c.release == nil {
		c.release = make(chan struct{})
		select {
		case holds <- c.release:
		default:
			log.Print("[hotkey] Still processing the previous dictation")
		}
	}
}

// detectKeyboard finds the first keyboard input device.
// It prefers /dev/input/by-path entries with "kbd" in the name,
// falling back to scanning /dev/input/event* for devices that emit EV_KEY.
func detectKeyboard() (string, error) {
	// Strategy 1: look in /dev/input/by-path for a keyboard symlink
	byPath := "/dev/input/by-path"
	if entries, err := os.ReadDir(byPath); err == nil {
		for _, e := range entries {
			name := e.Name()
			if strings.Contains(name, "kbd") || strings.Contains(name, "keyboard") {
				resolved, err := filepath.EvalSymlinks(filepath.Join(byPath, name))
				if err == nil {
					return resolved, nil
				}
			}
		}
	}

	// Strategy 2: look in /dev/input/by-id
	byID := "/dev/input/by-id"
	if entries, err := os.ReadDir(byID); err == nil {
		for _, e := range entries {
			name := e.Name()
			if strings.Contains(name, "kbd") || strings.Contains(name, "keyboard") {
				resolved, err := filepath.EvalSymlinks(filepath.Join(byID, name))
				if err == nil {
					return resolved, nil
				}
			}
		}
	}

	// Strategy 3: scan /dev/input/event* and check capabilities via /proc/bus/input/devices
	device, err := scanInputDevices()
	if err == nil {
		return device, nil
	}

	return "", fmt.Errorf("no keyboard device found — set LILT_DEVICE env var manually")
}

// scanInputDevices reads /proc/bus/input/devices to find a keyboard.
// A keyboard reports EV_KEY (0x1) and has many key bits set.
func scanInputDevices() (string, error) {
	data, err := os.ReadFile("/proc/bus/input/devices")
	if err != nil {
		return "", err
	}

	var currentHandlers []string
	var isKeyboard bool

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "H: Handlers=") {
			// e.g. "H: Handlers=sysrq kbd event3 leds"
			handlers := strings.TrimPrefix(line, "H: Handlers=")
			currentHandlers = strings.Fields(handlers)
			isKeyboard = false
			for _, h := range currentHandlers {
				if h == "kbd" {
					isKeyboard = true
				}
			}
		}

		// Blank line = end of device block
		if line == "" && isKeyboard && len(currentHandlers) > 0 {
			for _, h := range currentHandlers {
				if strings.HasPrefix(h, "event") {
					return "/dev/input/" + h, nil
				}
			}
			isKeyboard = false
			currentHandlers = nil
		}
	}

	return "", fmt.Errorf("no keyboard found in /proc/bus/input/devices")
}
