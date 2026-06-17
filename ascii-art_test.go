package main

import (
	"os"
	"strings"
	"testing"
)

// -------------------- NormalizeInput --------------------

func TestNormalizeInput(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"empty string stays empty", "", ""},
		{"plain text unchanged", "hello", "hello"},
		{"literal backslash-n converted to newline", `hello\nworld`, "hello\nworld"},
		{"windows CRLF converted to newline", "hello\r\nworld", "hello\nworld"},
		{"multiple literal backslash-n converted", `hello\nworld\nfoo`, "hello\nworld\nfoo"},
		{"multiple CRLF converted", "hello\r\nworld\r\nfoo", "hello\nworld\nfoo"},
		{"only literal backslash-n", `\n`, "\n"},
		{"only CRLF", "\r\n", "\n"},
		{"real newline untouched", "hello\nworld", "hello\nworld"},
		{"mixed CRLF and literal backslash-n", "hello\r\nworld" + `\n` + "foo", "hello\nworld\nfoo"},
		{"text with no special characters", "Hello There", "Hello There"},
		{"double literal backslash-n", `hello\n\nworld`, "hello\n\nworld"},
		{"double CRLF", "hello\r\n\r\nworld", "hello\n\nworld"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NormalizeInput(tt.input)
			if got != tt.expected {
				t.Errorf("NormalizeInput(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

// -------------------- ValidateInput --------------------

func TestValidateInput(t *testing.T) {
	asciiMap := make(map[rune][]string)
	for r := rune(32); r <= 126; r++ {
		asciiMap[r] = []string{"", "", "", "", "", "", "", ""}
	}

	tests := []struct {
		name      string
		input     string
		wantError bool
	}{
		{"empty string is valid", "", false},
		{"plain lowercase letters", "hello", false},
		{"plain uppercase letters", "HELLO", false},
		{"mixed case", "HeLlO", false},
		{"numbers", "12345", false},
		{"special printable characters", "!@#$%^&*()", false},
		{"space character", " ", false},
		{"newline is allowed and skipped", "hello\nworld", false},
		{"only newline", "\n", false},
		{"multiple newlines", "\n\n\n", false},
		{"full printable ASCII range", " !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~", false},
		{"valid text with newline and special chars", "Hello\nWorld!", false},
		{"unsupported character - tab", "hello\tworld", true},
		{"unsupported character - non-ASCII", "héllo", true},
		{"unsupported character - emoji", "hello😀", true},
		{"unsupported character - DEL (127)", string(rune(127)), true},
		{"unsupported character - below space (31)", string(rune(31)), true},
		{"unsupported char mixed with valid chars", "hello\x01world", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateInput(tt.input, asciiMap)
			if tt.wantError && err == nil {
				t.Errorf("ValidateInput(%q) expected error, got nil", tt.input)
			}
			if !tt.wantError && err != nil {
				t.Errorf("ValidateInput(%q) expected no error, got %v", tt.input, err)
			}
		})
	}
}

// -------------------- LoadBanner --------------------

func TestLoadBanner(t *testing.T) {
	t.Run("loads standard.txt successfully", func(t *testing.T) {
		asciiMap, err := LoadBanner("standard.txt")
		if err != nil {
			t.Fatalf("LoadBanner(standard.txt) returned error: %v", err)
		}
		if len(asciiMap) != 95 {
			t.Errorf("expected 95 characters in map, got %d", len(asciiMap))
		}
	})

	t.Run("loads shadow.txt successfully", func(t *testing.T) {
		asciiMap, err := LoadBanner("shadow.txt")
		if err != nil {
			t.Fatalf("LoadBanner(shadow.txt) returned error: %v", err)
		}
		if len(asciiMap) != 95 {
			t.Errorf("expected 95 characters in map, got %d", len(asciiMap))
		}
	})

	t.Run("loads thinkertoy.txt successfully", func(t *testing.T) {
		asciiMap, err := LoadBanner("thinkertoy.txt")
		if err != nil {
			t.Fatalf("LoadBanner(thinkertoy.txt) returned error: %v", err)
		}
		if len(asciiMap) != 95 {
			t.Errorf("expected 95 characters in map, got %d", len(asciiMap))
		}
	})

	t.Run("each character has exactly 8 rows", func(t *testing.T) {
		asciiMap, err := LoadBanner("standard.txt")
		if err != nil {
			t.Fatalf("LoadBanner returned error: %v", err)
		}
		for r := rune(32); r <= 126; r++ {
			rows, ok := asciiMap[r]
			if !ok {
				t.Errorf("character %q missing from map", r)
				continue
			}
			if len(rows) != 8 {
				t.Errorf("character %q has %d rows, want 8", r, len(rows))
			}
		}
	})

	t.Run("space character exists in map", func(t *testing.T) {
		asciiMap, err := LoadBanner("standard.txt")
		if err != nil {
			t.Fatalf("LoadBanner returned error: %v", err)
		}
		if _, ok := asciiMap[' ']; !ok {
			t.Error("space character missing from asciiMap")
		}
	})

	t.Run("file not found returns error", func(t *testing.T) {
		_, err := LoadBanner("nonexistent.txt")
		if err == nil {
			t.Error("expected error for missing file, got nil")
		}
	})

	t.Run("invalid banner format returns error", func(t *testing.T) {
		tmp, err := os.CreateTemp("", "badbanner-*.txt")
		if err != nil {
			t.Fatal(err)
		}
		defer os.Remove(tmp.Name())
		tmp.WriteString("this is not a valid banner file\n")
		tmp.Close()

		_, err = LoadBanner(tmp.Name())
		if err == nil {
			t.Error("expected error for invalid banner format, got nil")
		}
	})

	t.Run("CRLF banner file is handled correctly", func(t *testing.T) {
		data, err := os.ReadFile("standard.txt")
		if err != nil {
			t.Fatal(err)
		}
		tmp, err := os.CreateTemp("", "crlf-*.txt")
		if err != nil {
			t.Fatal(err)
		}
		defer os.Remove(tmp.Name())

		crlfData := []byte{}
		for _, b := range data {
			if b == '\n' {
				crlfData = append(crlfData, '\r')
			}
			crlfData = append(crlfData, b)
		}
		tmp.Write(crlfData)
		tmp.Close()

		asciiMap, err := LoadBanner(tmp.Name())
		if err != nil {
			t.Fatalf("LoadBanner with CRLF file returned error: %v", err)
		}
		if len(asciiMap) != 95 {
			t.Errorf("expected 95 characters, got %d", len(asciiMap))
		}
	})

	t.Run("all printable ASCII chars mapped (32-126)", func(t *testing.T) {
		asciiMap, err := LoadBanner("standard.txt")
		if err != nil {
			t.Fatalf("LoadBanner returned error: %v", err)
		}
		for r := rune(32); r <= 126; r++ {
			if _, ok := asciiMap[r]; !ok {
				t.Errorf("rune %d (%q) missing from asciiMap", r, r)
			}
		}
	})
}

// -------------------- GenerateArt --------------------

func TestGenerateArt(t *testing.T) {
	asciiMap, err := LoadBanner("standard.txt")
	if err != nil {
		t.Fatalf("failed to load standard.txt: %v", err)
	}

	t.Run("empty string returns empty", func(t *testing.T) {
		got := GenerateArt("", asciiMap)
		if got != "" {
			t.Errorf("expected empty string, got %q", got)
		}
	})

	t.Run("single newline prints one blank line", func(t *testing.T) {
		got := GenerateArt("\n", asciiMap)
		if got != "\n" {
			t.Errorf("expected single newline, got %q", got)
		}
	})

	t.Run("hello produces 8 rows of art", func(t *testing.T) {
		got := GenerateArt("hello", asciiMap)
		lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
		if len(lines) != 8 {
			t.Errorf("expected 8 rows, got %d", len(lines))
		}
	})

	t.Run("hello\\n adds blank line after art", func(t *testing.T) {
		got := GenerateArt("hello\n", asciiMap)
		lines := strings.Split(got, "\n")
		if len(lines) != 10 {
			t.Errorf("expected 10 split elements, got %d: %q", len(lines), got)
		}
	})

	t.Run("hello\\nthere produces two art blocks with no extra blank between", func(t *testing.T) {
		got := GenerateArt("hello\nthere", asciiMap)
		lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
		if len(lines) != 16 {
			t.Errorf("expected 16 rows, got %d", len(lines))
		}
	})

	t.Run("hello\\n\\nthere has one blank line between blocks", func(t *testing.T) {
		got := GenerateArt("hello\n\nthere", asciiMap)
		lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
		if len(lines) != 17 {
			t.Errorf("expected 17 rows, got %d", len(lines))
		}
		if lines[8] != "" {
			t.Errorf("expected blank line at index 8, got %q", lines[8])
		}
	})

	t.Run("output ends with newline for non-empty input", func(t *testing.T) {
		got := GenerateArt("hello", asciiMap)
		if !strings.HasSuffix(got, "\n") {
			t.Errorf("expected output to end with newline, got %q", got)
		}
	})

	t.Run("single space produces 8 rows", func(t *testing.T) {
		got := GenerateArt(" ", asciiMap)
		lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
		if len(lines) != 8 {
			t.Errorf("expected 8 rows for space, got %d", len(lines))
		}
	})

	t.Run("Hello There produces 8 rows on one line", func(t *testing.T) {
		got := GenerateArt("Hello There", asciiMap)
		lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
		if len(lines) != 8 {
			t.Errorf("expected 8 rows for single-line input, got %d", len(lines))
		}
	})

	t.Run("multiple consecutive newlines", func(t *testing.T) {
		got := GenerateArt("\n\n\n", asciiMap)
		if got != "\n\n\n" {
			t.Errorf("expected 3 newlines, got %q", got)
		}
	})

	t.Run("numbers generate art", func(t *testing.T) {
		got := GenerateArt("123", asciiMap)
		lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
		if len(lines) != 8 {
			t.Errorf("expected 8 rows for numbers, got %d", len(lines))
		}
	})

	t.Run("special characters generate art", func(t *testing.T) {
		got := GenerateArt("!@#", asciiMap)
		lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
		if len(lines) != 8 {
			t.Errorf("expected 8 rows for special chars, got %d", len(lines))
		}
	})

	t.Run("shadow banner generates art", func(t *testing.T) {
		shadowMap, err := LoadBanner("shadow.txt")
		if err != nil {
			t.Fatalf("failed to load shadow.txt: %v", err)
		}
		got := GenerateArt("hello", shadowMap)
		lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
		if len(lines) != 8 {
			t.Errorf("expected 8 rows, got %d", len(lines))
		}
	})

	t.Run("thinkertoy banner generates art", func(t *testing.T) {
		thinkMap, err := LoadBanner("thinkertoy.txt")
		if err != nil {
			t.Fatalf("failed to load thinkertoy.txt: %v", err)
		}
		got := GenerateArt("hello", thinkMap)
		lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
		if len(lines) != 8 {
			t.Errorf("expected 8 rows, got %d", len(lines))
		}
	})
}

// -------------------- GetInputAndBanner --------------------

func TestGetInputAndBanner(t *testing.T) {
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	t.Run("no arguments returns error", func(t *testing.T) {
		os.Args = []string{"cmd"}
		_, _, err := GetInputAndBanner()
		if err == nil {
			t.Error("expected error for no arguments, got nil")
		}
	})

	t.Run("too many arguments returns error", func(t *testing.T) {
		os.Args = []string{"cmd", "hello", "standard", "extra"}
		_, _, err := GetInputAndBanner()
		if err == nil {
			t.Error("expected error for too many arguments, got nil")
		}
	})

	t.Run("one argument defaults to standard banner", func(t *testing.T) {
		os.Args = []string{"cmd", "hello"}
		input, banner, err := GetInputAndBanner()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if input != "hello" {
			t.Errorf("expected input %q, got %q", "hello", input)
		}
		if banner != "standard.txt" {
			t.Errorf("expected banner %q, got %q", "standard.txt", banner)
		}
	})

	t.Run("standard banner argument", func(t *testing.T) {
		os.Args = []string{"cmd", "hello", "standard"}
		_, banner, err := GetInputAndBanner()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if banner != "standard.txt" {
			t.Errorf("expected %q, got %q", "standard.txt", banner)
		}
	})

	t.Run("shadow banner argument", func(t *testing.T) {
		os.Args = []string{"cmd", "hello", "shadow"}
		_, banner, err := GetInputAndBanner()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if banner != "shadow.txt" {
			t.Errorf("expected %q, got %q", "shadow.txt", banner)
		}
	})

	t.Run("thinkertoy banner argument", func(t *testing.T) {
		os.Args = []string{"cmd", "hello", "thinkertoy"}
		_, banner, err := GetInputAndBanner()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if banner != "thinkertoy.txt" {
			t.Errorf("expected %q, got %q", "thinkertoy.txt", banner)
		}
	})

	t.Run("invalid banner returns error", func(t *testing.T) {
		os.Args = []string{"cmd", "hello", "invalid"}
		_, _, err := GetInputAndBanner()
		if err == nil {
			t.Error("expected error for invalid banner, got nil")
		}
	})

	t.Run("empty string input is valid", func(t *testing.T) {
		os.Args = []string{"cmd", ""}
		input, _, err := GetInputAndBanner()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if input != "" {
			t.Errorf("expected empty input, got %q", input)
		}
	})

	t.Run("input with spaces", func(t *testing.T) {
		os.Args = []string{"cmd", "hello world"}
		input, _, err := GetInputAndBanner()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if input != "hello world" {
			t.Errorf("expected %q, got %q", "hello world", input)
		}
	})

	t.Run("input with special characters", func(t *testing.T) {
		os.Args = []string{"cmd", "hello!@#"}
		input, _, err := GetInputAndBanner()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if input != "hello!@#" {
			t.Errorf("expected %q, got %q", "hello!@#", input)
		}
	})
}
