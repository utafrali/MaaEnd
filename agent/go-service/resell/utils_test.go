package resell

import "testing"

func TestExtractPriceFromText(t *testing.T) {
	tests := []struct {
		input   string
		want    int
		wantOk  bool
	}{
		{"2298", 2298, true},
		{"12298", 2298, true},  // stray leading '1'
		{"1299", 1299, true},   // legit 4-digit starting with '1'
		{"999", 999, true},
		{"1000", 1000, true},
		{"9999", 9999, true},
		{"", 0, false},
		{"abc", 0, false},
		{"¥2298", 2298, true},
	}
	for _, tt := range tests {
		got, ok := extractPriceFromText(tt.input)
		if ok != tt.wantOk || got != tt.want {
			t.Errorf("extractPriceFromText(%q) = (%d, %v), want (%d, %v)",
				tt.input, got, ok, tt.want, tt.wantOk)
		}
	}
}
