package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestBuildPattern(t *testing.T) {
	pattern := buildPattern([]string{"TODO", "FIXME"})

	tests := []struct {
		line  string
		want  bool
		tag   string
		extra string
	}{
		{"// TODO: fix this", true, "TODO", "fix this"},
		{"// FIXME handle nil case", true, "FIXME", "handle nil case"},
		{"// NOTE: not a tag", false, "", ""},
		{"the word TODONE should not match", false, "", ""},
	}

	for _, tt := range tests {
		m := pattern.FindStringSubmatch(tt.line)
		if tt.want && m == nil {
			t.Errorf("expected match for %q, got none", tt.line)
			continue
		}
		if !tt.want {
			if m != nil {
				t.Errorf("expected no match for %q, got %v", tt.line, m)
			}
			continue
		}
		if m[1] != tt.tag {
			t.Errorf("line %q: got tag %q, want %q", tt.line, m[1], tt.tag)
		}
	}
}

func TestScan(t *testing.T) {
	dir := t.TempDir()

	writeFile(t, filepath.Join(dir, "a.go"), "package a\n// TODO: refactor this\nfunc a() {}\n")
	writeFile(t, filepath.Join(dir, "b.go"), "package b\n// FIXME broken\n// regular comment\n")

	skipDir := filepath.Join(dir, "node_modules")
	if err := os.MkdirAll(skipDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(skipDir, "c.go"), "// TODO: should be skipped\n")

	pattern := buildPattern([]string{"TODO", "FIXME"})
	matches, err := scan(dir, pattern, defaultSkipDirs)
	if err != nil {
		t.Fatal(err)
	}

	if len(matches) != 2 {
		t.Fatalf("got %d matches, want 2: %+v", len(matches), matches)
	}
}

func TestScanFileSkipsBinary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bin.dat")
	if err := os.WriteFile(path, []byte{0x00, 0x01, 'T', 'O', 'D', 'O'}, 0o644); err != nil {
		t.Fatal(err)
	}

	pattern := buildPattern([]string{"TODO"})
	matches, err := scanFile(path, pattern)
	if err != nil {
		t.Fatal(err)
	}
	if matches != nil {
		t.Errorf("expected no matches for binary file, got %v", matches)
	}
}

func TestPrintReportEmpty(t *testing.T) {
	f, err := os.CreateTemp("", "report")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	defer f.Close()

	printReport(f, nil)

	f.Seek(0, 0)
	var buf bytes.Buffer
	buf.ReadFrom(f)
	if buf.String() != "no matches found\n" {
		t.Errorf("got %q", buf.String())
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
