package scanner

import (
	"testing"
)

func TestOUILookup_Lookup(t *testing.T) {
	lookup := NewOUILookup()

	// 加载测试数据
	err := lookup.LoadOUIDatabase("../data/oui.txt")
	if err != nil {
		t.Logf("Warning: Could not load OUI database: %v", err)
		// 继续测试，使用空数据库
	}

	tests := []struct {
		name     string
		mac      string
		expected string
	}{
		{
			name:     "TP-LINK MAC lowercase",
			mac:      "00:14:78:dd:ee:ff",
			expected: "TP-LINK TECHNOLOGIES CO.,LTD.",
		},
		{
			name:     "TP-LINK MAC uppercase",
			mac:      "00:14:78:AA:BB:CC",
			expected: "TP-LINK TECHNOLOGIES CO.,LTD.",
		},
		{
			name:     "Xiaomi MAC",
			mac:      "64:09:80:11:22:33",
			expected: "Xiaomi Communications Co.,LTD",
		},
		{
			name:     "Dell MAC",
			mac:      "00:08:A0:11:22:33",
			expected: "Dell Inc.",
		},
		{
			name:     "Google MAC",
			mac:      "00:1A:11:11:22:33",
			expected: "Google LLC",
		},
		{
			name:     "Microsoft MAC",
			mac:      "00:0D:3A:aa:bb:cc",
			expected: "Microsoft Corporation",
		},
		{
			name:     "Unknown MAC",
			mac:      "FF:FF:FF:11:22:33",
			expected: "Unknown",
		},
		{
			name:     "Invalid MAC short",
			mac:      "00:11:22",
			expected: "Unknown",
		},
		{
			name:     "Empty MAC",
			mac:      "",
			expected: "Unknown",
		},
		{
			name:     "MAC with dash separator",
			mac:      "00-14-78-dd-ee-ff",
			expected: "TP-LINK TECHNOLOGIES CO.,LTD.",
		},
		{
			name:     "MAC with no separator",
			mac:      "001478ddeeff",
			expected: "TP-LINK TECHNOLOGIES CO.,LTD.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := lookup.Lookup(tt.mac)
			if result != tt.expected {
				t.Errorf("Lookup(%q) = %q, want %q", tt.mac, result, tt.expected)
			}
		})
	}
}

func TestOUILookup_ThreadSafety(t *testing.T) {
	lookup := NewOUILookup()

	// 加载测试数据
	_ = lookup.LoadOUIDatabase("../data/oui.txt")

	// 并发读取测试
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			defer func() { done <- true }()
			for j := 0; j < 100; j++ {
				_ = lookup.Lookup("00:1B:63:11:22:33")
				_ = lookup.Lookup("FF:FF:FF:11:22:33")
			}
		}()
	}

	// 等待所有 goroutine 完成
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestNormalizeMAC(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "lowercase with colon",
			input:    "aa:bb:cc:dd:ee:ff",
			expected: "AA:BB:CC:DD:EE:FF",
		},
		{
			name:     "uppercase with colon",
			input:    "AA:BB:CC:DD:EE:FF",
			expected: "AA:BB:CC:DD:EE:FF",
		},
		{
			name:     "mixed case with colon",
			input:    "Aa:Bb:Cc:Dd:Ee:Ff",
			expected: "AA:BB:CC:DD:EE:FF",
		},
		{
			name:     "with dash",
			input:    "AA-BB-CC-DD-EE-FF",
			expected: "AA:BB:CC:DD:EE:FF",
		},
		{
			name:     "with dot",
			input:    "AA.BB.CC.DD.EE.FF",
			expected: "AA:BB:CC:DD:EE:FF",
		},
		{
			name:     "no separator",
			input:    "aabbccddeeff",
			expected: "AA:BB:CC:DD:EE:FF",
		},
		{
			name:     "mixed separators",
			input:    "aa:bb-cc.dd-ee:ff",
			expected: "AA:BB:CC:DD:EE:FF",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := normalizeMAC(tt.input)
			if result != tt.expected {
				t.Errorf("normalizeMAC(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestExtractOUI(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "standard MAC",
			input:    "AA:BB:CC:DD:EE:FF",
			expected: "AA:BB:CC",
		},
		{
			name:     "lowercase MAC",
			input:    "aa:bb:cc:dd:ee:ff",
			expected: "aa:bb:cc",
		},
		{
			name:     "normalized MAC",
			input:    "AA:BB:CC:DD:EE:FF",
			expected: "AA:BB:CC",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractOUI(tt.input)
			if result != tt.expected {
				t.Errorf("extractOUI(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestIsValidOUIFormat(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{
			name:     "valid OUI uppercase",
			input:    "AA:BB:CC",
			expected: true,
		},
		{
			name:     "valid OUI lowercase",
			input:    "aa:bb:cc",
			expected: false, // 需要大写
		},
		{
			name:     "invalid OUI wrong format",
			input:    "AA:BB",
			expected: false,
		},
		{
			name:     "invalid OUI too many parts",
			input:    "AA:BB:CC:DD",
			expected: false,
		},
		{
			name:     "invalid OUI invalid chars",
			input:    "AA:BB:GG",
			expected: false,
		},
		{
			name:     "invalid OUI no separator",
			input:    "AABBCC",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidOUIFormat(tt.input)
			if result != tt.expected {
				t.Errorf("isValidOUIFormat(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestOUILookup_GetOUICount(t *testing.T) {
	lookup := NewOUILookup()

	// 空数据库
	count := lookup.GetOUICount()
	if count != 0 {
		t.Errorf("Empty database count = %d, want 0", count)
	}

	// 加载数据后
	err := lookup.LoadOUIDatabase("../data/oui.txt")
	if err != nil {
		t.Logf("Warning: Could not load OUI database: %v", err)
	}

	count = lookup.GetOUICount()
	if count == 0 {
		t.Error("Expected non-zero count after loading database")
	}

	t.Logf("Loaded %d OUI entries", count)
}

func BenchmarkOUILookup_Lookup(b *testing.B) {
	lookup := NewOUILookup()
	_ = lookup.LoadOUIDatabase("../data/oui.txt")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = lookup.Lookup("00:1B:63:11:22:33")
	}
}
