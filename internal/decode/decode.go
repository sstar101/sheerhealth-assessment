package decode

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"strings"
)

func ReadInput(path string) ([]byte, error) {
	if path == "" || path == "-" {
		return io.ReadAll(os.Stdin)
	}
	return os.ReadFile(path)
}

func DecodeNDJSON(input []byte) ([][]byte, error) {
	trimmed := strings.TrimSpace(string(input))
	if trimmed == "" {
		return nil, fmt.Errorf("input is empty")
	}

	decoded, err := base64.StdEncoding.DecodeString(trimmed)
	if err != nil {
		decoded, err = base64.RawStdEncoding.DecodeString(trimmed)
		if err != nil {
			return nil, fmt.Errorf("base64 decode: %w", err)
		}
	}

	text := string(decoded)
	lines := strings.Split(text, "\n")
	out := make([][]byte, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		out = append(out, []byte(line))
	}

	if len(out) == 0 {
		return nil, fmt.Errorf("no NDJSON lines found after decode")
	}

	return out, nil
}
