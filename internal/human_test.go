package ls

import "testing"

func TestHumanSize(t *testing.T) {
	tests := []struct {
		size int64
		want string
	}{
		{0, "0"},
		{1, "1"},
		{1023, "1023"},
		{1024, "1.0K"},
		{1025, "1.1K"},
		{1500, "1.5K"},
		{10239, "10K"},
		{10240, "10K"},
		{10241, "11K"},
		{1000000, "977K"},
		{1048575, "1.0M"},
		{1048576, "1.0M"},
		{1048577, "1.1M"},
		{9961473, "9.6M"},
		{2 << 30, "2.0G"},
		{1000 << 30, "1000G"},
		{1023 << 30, "1023G"},
		{1 << 40, "1.0T"},
		{1 << 50, "1.0P"},
		{1 << 60, "1.0E"},
		{1<<63 - 1, "8.0E"},
	}
	for _, tt := range tests {
		if got := humanSize(tt.size); got != tt.want {
			t.Errorf("humanSize(%d) = %q, want %q", tt.size, got, tt.want)
		}
	}
}

func TestTotalLineHuman(t *testing.T) {
	// 8 blocks of 512 bytes are 4 blocks of 1024 bytes: 4096 bytes.
	if got := totalLine([]Entry{{Blocks: 8}}, true); got != "total 4.0K" {
		t.Errorf("got %q", got)
	}
	if got := totalLine(nil, true); got != "total 0" {
		t.Errorf("got %q", got)
	}
	if got := totalLine([]Entry{{Blocks: 8}}, false); got != "total 4" {
		t.Errorf("got %q", got)
	}
}
