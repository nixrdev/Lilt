package hotkey

import "testing"

func TestCtrlAltHold(t *testing.T) {
	for _, keys := range [][2]uint16{{keyLeftCtrl, keyRightAlt}, {keyLeftAlt, keyRightCtrl}} {
		holds := make(chan Hold, 2)
		c := chord{keys: make(map[uint16]bool)}
		c.handleEvent(keys[0], keyPress, holds)
		c.handleEvent(999, keyPress, holds)
		if len(holds) != 0 {
			t.Fatal("single modifier started a recording")
		}
		c.handleEvent(keys[1], keyPress, holds)
		if len(holds) != 1 {
			t.Fatal("expected a recording")
		}
		release := <-holds
		c.handleEvent(keys[1], 2, holds)
		if len(holds) != 0 {
			t.Fatal("repeat started a second recording")
		}
		select {
		case <-release:
			t.Fatal("released early")
		default:
		}
		c.handleEvent(keys[0], keyRelease, holds)
		select {
		case <-release:
		default:
			t.Fatal("expected release")
		}
	}
}

func TestBusyHoldDoesNotReleaseNextRecording(t *testing.T) {
	holds := make(chan Hold, 1)
	holds <- nil // worker unavailable
	c := chord{keys: make(map[uint16]bool)}
	c.handleEvent(keyLeftCtrl, keyPress, holds)
	c.handleEvent(keyLeftAlt, keyPress, holds)
	c.handleEvent(keyLeftAlt, keyRelease, holds)
	<-holds
	c.handleEvent(keyLeftAlt, keyPress, holds)
	if len(holds) != 1 {
		t.Fatal("expected a fresh recording")
	}
	release := <-holds
	select {
	case <-release:
		t.Fatal("stale release")
	default:
	}
}
