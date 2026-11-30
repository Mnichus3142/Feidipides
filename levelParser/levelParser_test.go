package levelParser

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLevelParser(t *testing.T) {
	tests := []struct {
		name string
		msg  string
		want string
	}{
		{name: "json level error", msg: `{"level":"error","msg":"boom"}`, want: "error"},
		{name: "json severity warn", msg: `{"severity":"WARN","msg":"slow"}`, want: "warn"},
		{name: "plain ERROR boom", msg: "ERROR boom", want: "error"},
		{name: "plain with brackets", msg: "[FATAL] crashed", want: "fatal"},
		{name: "no false positive interrupted", msg: "interrupted by user", want: "info"},
		{name: "no false positive stderr word", msg: "writing to stderr buffer", want: "info"},
		{name: "default info", msg: "started ok", want: "info"},
		{name: "highest wins", msg: "warn then ERROR in same line", want: "error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, LevelParser(tt.msg))
		})
	}
}
