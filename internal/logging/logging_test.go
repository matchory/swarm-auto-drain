package logging

import (
	"log/slog"
	"testing"
)

func TestSetup_LevelMapping(t *testing.T) {
	cases := map[string]slog.Level{
		"debug": slog.LevelDebug,
		"info":  slog.LevelInfo,
		"warn":  slog.LevelWarn,
		"error": slog.LevelError,
		"":      slog.LevelInfo,
		"bogus": slog.LevelInfo,
		"DEBUG": slog.LevelInfo,
	}
	for in, want := range cases {
		t.Run(in, func(t *testing.T) {
			prev := slog.Default()
			t.Cleanup(func() { slog.SetDefault(prev) })

			Setup(in)
			got := slog.Default()
			if got == prev {
				t.Fatal("Setup did not replace the default logger")
			}
			if !got.Enabled(t.Context(), want) {
				t.Fatalf("level %q: target level %v not enabled", in, want)
			}
			belowWant := want - 1
			if want != slog.LevelDebug && got.Enabled(t.Context(), belowWant) {
				t.Fatalf("level %q: a level below the target (%v) was enabled", in, belowWant)
			}
		})
	}
}
