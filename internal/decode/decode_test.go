package decode

import (
	"encoding/base64"
	"testing"
)

func TestDecodeNDJSON(t *testing.T) {
	raw := base64.StdEncoding.EncodeToString([]byte(`{"a":1}

{"b":2}
`))

	lines, err := DecodeNDJSON([]byte(raw))
	if err != nil {
		t.Fatalf("DecodeNDJSON: %v", err)
	}
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2", len(lines))
	}
}

func TestDecodeNDJSONSkipsBlankLines(t *testing.T) {
	raw := base64.StdEncoding.EncodeToString([]byte("\n\n{\"x\":1}\n  \n"))

	lines, err := DecodeNDJSON([]byte(raw))
	if err != nil {
		t.Fatalf("DecodeNDJSON: %v", err)
	}
	if len(lines) != 1 {
		t.Fatalf("got %d lines, want 1", len(lines))
	}
}

func TestDecodeNDJSONInvalidBase64(t *testing.T) {
	_, err := DecodeNDJSON([]byte("not-valid-base64!!!"))
	if err == nil {
		t.Fatal("expected error for invalid base64")
	}
}
