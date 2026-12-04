package main

import (
	"strings"
	"testing"

	"github.com/JonasPf/agent-plugins/internal/servetest"
)

// A host that loads tools only when searched shows a model their names and the
// server's instructions. "voiceover_review" does not say that it is where a
// script is written, and models built a page of their own instead.
func TestTheInstructionsNameThePageForWritingAScript(t *testing.T) {
	got := servetest.Client(t, manifest, tools, runs, pages...).InitializeResult().Instructions
	for _, want := range []string{"voiceover_review", "write", "script"} {
		if !strings.Contains(got, want) {
			t.Errorf("the server's instructions do not say %q:\n%s", want, got)
		}
	}
}
