package logs

import (
	"testing"

	"github.com/wailsapp/wails/v2/pkg/logger"
)

func TestWailsLevel(t *testing.T) {
	t.Parallel()

	cases := []struct {
		level Level
		want  logger.LogLevel
	}{
		{level: LogLevelNormal, want: logger.INFO},
		{level: LogLevelDebug, want: logger.DEBUG},
		{level: LogLevelTrace, want: logger.TRACE},
		{level: LogLevelTrace + 1, want: logger.TRACE},
	}

	for _, test := range cases {
		if got := WailsLevel(test.level); got != test.want {
			t.Fatalf("level %d: got %s want %s", test.level, got, test.want)
		}
	}
}
