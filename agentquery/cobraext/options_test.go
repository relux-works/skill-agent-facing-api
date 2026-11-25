package cobraext

import (
	"bytes"
	"strings"
	"testing"
)

func TestQueryCommandWithOptionsDefaultCompact(t *testing.T) {
	s := newTestSchema(t)
	cmd := QueryCommandWithOptions(s, CommandOptions{DefaultFormat: "compact"})
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"list() { id }"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("expected default compact format without --format flag, got err: %v", err)
	}
	if !strings.Contains(buf.String(), "T1") {
		t.Fatalf("unexpected output: %s", buf.String())
	}
}
