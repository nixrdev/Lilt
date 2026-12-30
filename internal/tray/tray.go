package tray

import "fyne.io/systray"

type Tray struct {
	idle, recording, failed []byte
}

func New() *Tray {
	return &Tray{generateIdleIcon(64), generateActiveIcon(64), generateErrorIcon(64)}
}

func (t *Tray) Run(quit func()) {
	systray.Run(func() {
		item := systray.AddMenuItem("Quit Lilt", "Stop local dictation")
		go func() {
			<-item.ClickedCh
			quit()
		}()
	}, nil)
}

func (t *Tray) Idle()                { t.show(t.idle, "Ready") }
func (t *Tray) Recording()           { t.show(t.recording, "Recording") }
func (t *Tray) Transcribing()        { t.show(t.idle, "Transcribing") }
func (t *Tray) Error(message string) { t.show(t.failed, message) }

func (t *Tray) show(icon []byte, status string) {
	systray.SetIcon(icon)
	systray.SetTitle("Lilt — " + status)
	systray.SetTooltip("Lilt — " + status)
}
