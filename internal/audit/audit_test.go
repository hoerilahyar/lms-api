package audit

import (
	"strings"
	"testing"
)

func TestEncodeRedactsSecrets(t *testing.T) {
	got := string(encode(row{"email": "a@b.c", "password": "hash-asli"}))

	if strings.Contains(got, "hash-asli") || !strings.Contains(got, "[REDACTED]") {
		t.Fatalf("password bocor: %s", got)
	}
}
