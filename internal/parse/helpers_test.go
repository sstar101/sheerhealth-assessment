package parse

import (
	"testing"
	"time"
)

func TestParseMoney(t *testing.T) {
	tests := []struct {
		name    string
		input   any
		want    int64
		wantErr bool
	}{
		{"float dollars", 1500.00, 150000, false},
		{"string with dollar sign", "$1,500.00", 150000, false},
		{"integer cents-like", int64(150000), 150000, false},
		{"percent string amount", "25", 2500, false},
		{"zero string", "", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseMoney(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseMoney() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("parseMoney() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestParseDOB(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"1990-04-12", "1990-04-12"},
		{"04/12/1990", "1990-04-12"},
		{"07/15/1995", "1995-07-15"},
	}

	for _, tt := range tests {
		got, err := parseDOB(tt.input)
		if err != nil {
			t.Fatalf("parseDOB(%q): %v", tt.input, err)
		}
		if got != tt.want {
			t.Fatalf("parseDOB(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestParsePercent(t *testing.T) {
	tests := []struct {
		input any
		want  float64
	}{
		{0.2, 0.2},
		{20, 0.2},
		{"20%", 0.2},
	}

	for _, tt := range tests {
		got, err := parsePercent(tt.input)
		if err != nil {
			t.Fatalf("parsePercent(%v): %v", tt.input, err)
		}
		if got == nil || *got != tt.want {
			t.Fatalf("parsePercent(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestDetermineCurrentCoverage(t *testing.T) {
	now := mustDate(t, "2026-06-12")

	tests := []struct {
		name      string
		status    string
		effective string
		end       string
		want      bool
	}{
		{"active in range", "active", "2026-01-01", "2026-12-31", true},
		{"terminated expired", "terminated", "2024-01-01", "2024-12-31", false},
		{"active but ended", "active", "2025-01-01", "2025-12-31", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := determineCurrentCoverage(nil, nil, tt.status, tt.effective, tt.end, now)
			if got != tt.want {
				t.Fatalf("determineCurrentCoverage() = %v, want %v", got, tt.want)
			}
		})
	}
}

func mustDate(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}
