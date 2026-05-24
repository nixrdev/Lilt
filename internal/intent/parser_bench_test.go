package intent

import (
	"testing"
)

func makeTestRegistry() *Registry {
	return &Registry{
		Commands: []CommandDef{
			{Name: "lock screen", Aliases: []string{"lock the screen", "screen lock", "lock my screen", "lock computer"}, Exec: "loginctl lock-session"},
			{Name: "volume up", Aliases: []string{"turn up volume", "increase volume", "louder", "sound up"}, Exec: "pactl set-sink-volume @DEFAULT_SINK@ +10%"},
			{Name: "volume down", Aliases: []string{"turn down volume", "decrease volume", "quieter", "sound down", "lower volume"}, Exec: "pactl set-sink-volume @DEFAULT_SINK@ -10%"},
			{Name: "mute", Aliases: []string{"toggle mute", "mute audio", "silence", "unmute"}, Exec: "pactl set-sink-mute @DEFAULT_SINK@ toggle"},
			{Name: "take screenshot", Aliases: []string{"screenshot", "capture screen", "grab screenshot", "snap screen"}, Exec: "gnome-screenshot &"},
			{Name: "screenshot area", Aliases: []string{"capture area", "screenshot selection", "select screenshot", "grab area"}, Exec: "gnome-screenshot -a &"},
			{Name: "empty trash", Aliases: []string{"clear trash", "delete trash", "empty bin"}, Exec: "gio trash --empty"},
			{Name: "system monitor", Aliases: []string{"open system monitor", "task manager", "show processes", "process monitor"}, Exec: "gnome-system-monitor &"},
			{Name: "open terminal", Aliases: []string{"new terminal", "launch terminal", "open console", "start terminal", "terminal please"}, Exec: "gnome-terminal &"},
			{Name: "open browser", Aliases: []string{"launch browser", "open firefox", "start browser", "open internet", "launch firefox"}, Exec: "firefox &"},
			{Name: "open files", Aliases: []string{"open file manager", "launch nautilus", "open folder", "file explorer", "open nautilus"}, Exec: "nautilus &"},
			{Name: "show ip", Aliases: []string{"what is my ip", "my ip address", "show ip address", "check ip", "local ip"}, Exec: "hostname -I | awk '{print $1}'"},
			{Name: "show disk usage", Aliases: []string{"disk space", "how much disk", "disk usage", "storage usage", "check disk"}, Exec: "df -h / | tail -1 | awk '{print \"Used: \" $3 \" / \" $2 \" (\" $5 \")\"}'"},
			{Name: "show memory", Aliases: []string{"memory usage", "how much ram", "ram usage", "check memory", "free memory"}, Exec: "free -h | awk '/^Mem:/ {print \"Used: \" $3 \" / \" $2}'"},
			{Name: "show uptime", Aliases: []string{"system uptime", "how long running", "uptime", "check uptime"}, Exec: "uptime -p"},
			{Name: "check ports", Aliases: []string{"show open ports", "listening ports", "open ports", "network ports"}, Exec: "ss -tlnp | awk 'NR>1 {print $4}' | head -10"},
			{Name: "clear clipboard", Aliases: []string{"empty clipboard", "wipe clipboard", "reset clipboard"}, Exec: "echo -n '' | xclip -selection clipboard"},
			{Name: "open calendar", Aliases: []string{"show calendar", "launch calendar", "open gnome calendar"}, Exec: "gnome-calendar &"},
			{Name: "open calculator", Aliases: []string{"launch calculator", "show calculator", "open calc"}, Exec: "gnome-calculator &"},
			{Name: "open spotify", Aliases: []string{"launch spotify", "start spotify", "play music", "open music"}, Exec: "spotify &"},
			{Name: "pause music", Aliases: []string{"pause", "pause song", "stop music", "pause spotify"}, Exec: "playerctl pause"},
			{Name: "play music", Aliases: []string{"resume", "play", "resume music", "play song"}, Exec: "playerctl play"},
			{Name: "next song", Aliases: []string{"next track", "skip", "skip song", "next music"}, Exec: "playerctl next"},
			{Name: "previous song", Aliases: []string{"previous track", "go back", "last song", "prev track"}, Exec: "playerctl previous"},
			{Name: "now playing", Aliases: []string{"what song", "current song", "what is playing", "song info"}, Exec: "playerctl metadata --format '{{artist}} — {{title}}'"},
			{Name: "reload commands", Aliases: []string{"refresh commands", "reload config", "update commands", "refresh config"}, Exec: "pkill -SIGHUP voxctrl"},
			{Name: "voxctrl status", Aliases: []string{"daemon status", "is voxctrl running", "voice status", "check daemon"}, Exec: "systemctl --user is-active voxctrl"},
			{Name: "show session log", Aliases: []string{"voice history", "command history", "session history", "what did i say", "recent commands"}, Exec: "sqlite3 ~/.local/share/voxctrl/sessions.db 'SELECT intent FROM sessions ORDER BY id DESC LIMIT 8'"},
		},
	}
}

func BenchmarkParserResolveExactMatch(b *testing.B) {
	reg := makeTestRegistry()
	p := NewParser(reg)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = p.Resolve("open browser")
	}
}

func BenchmarkParserResolveFuzzyMatch(b *testing.B) {
	reg := makeTestRegistry()
	p := NewParser(reg)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = p.Resolve("turn up the volumme") // intentional typo
	}
}

func BenchmarkParserResolveNoMatch(b *testing.B) {
	reg := makeTestRegistry()
	p := NewParser(reg)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = p.Resolve("zzzzzzzzz")
	}
}

func BenchmarkNormalize(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = normalize("Open Spotify!!!")
	}
}

func BenchmarkTokenMatch(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = tokenMatch("open browser", "open browser")
	}
}

func BenchmarkApplyWhisperFixes(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = applywhisperFixes("turn up the volumme")
	}
}

func BenchmarkFullResolvePipeline(b *testing.B) {
	reg := makeTestRegistry()
	p := NewParser(reg)
	inputs := []string{
		"open browser",
		"turn up the volume",
		"lock my screen",
		"what is my ip address",
		"take a screenshot please",
		"pause the music",
		"show me the calendar",
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = p.Resolve(inputs[i%len(inputs)])
	}
}
