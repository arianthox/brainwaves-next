package platform

import "testing"

func TestRedactIdentifier(t *testing.T) {
	if got := RedactIdentifier("device1234"); got != "de****34" {
		t.Fatalf("unexpected redaction: %s", got)
	}
}
