package executor

import (
	"testing"
)

func BenchmarkShellActionValidateExisting(b *testing.B) {
	a := NewShellAction("ls", "ls -la")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = a.Validate()
	}
}

func BenchmarkShellActionValidateMissing(b *testing.B) {
	a := NewShellAction("missing", "this_binary_definitely_does_not_exist_12345")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = a.Validate()
	}
}

func BenchmarkFirstExternalBinary(b *testing.B) {
	commands := []string{
		"spotify",
		"gnome-screenshot -a &",
		"pactl set-sink-volume @DEFAULT_SINK@ +10%",
		"echo hello | xclip -selection clipboard",
		"df -h / | tail -1 | awk '{print $1}'",
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = firstExternalBinary(commands[i%len(commands)])
	}
}

func BenchmarkExtractMissingCommand(b *testing.B) {
	stderr := "bash: spotify: command not found\n"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = extractMissingCommand(stderr)
	}
}
