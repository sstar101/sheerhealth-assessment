package summarize

import "testing"

func TestComputeRemaining(t *testing.T) {
	tests := []struct {
		deductible, spent, want int64
	}{
		{150000, 32000, 118000},
		{200000, 250000, 0},
		{0, 0, 0},
	}

	for _, tt := range tests {
		got := computeRemaining(tt.deductible, tt.spent)
		if got != tt.want {
			t.Fatalf("computeRemaining(%d, %d) = %d, want %d", tt.deductible, tt.spent, got, tt.want)
		}
	}
}
