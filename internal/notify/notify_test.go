package notify

import "testing"

func TestSend(t *testing.T) {
	Send("Test Timer", "Focus session completed", true)
}

func TestSendSpecialCharacters(t *testing.T) {
	// Must not panic when passed quotes, shell metacharacters, XML tags, or newlines.
	Send(`Timer "quoted" $(whoami)`, "Line 1\nLine 2 <tag> 'single' & $env:PATH", false)
}
