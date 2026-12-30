package fzf

import (
	"os"
	"runtime"
	"testing"
)

func TestHistory(t *testing.T) {
	maxHistory := 50

	// Invalid arguments
	var paths []string
	if runtime.GOOS == "windows" {
		// GOPATH should exist, so we shouldn't be able to override it
		paths = []string{os.Getenv("GOPATH")}
	} else {
		paths = []string{"/etc", "/proc"}
	}

	for _, path := range paths {
		if _, e := NewHistory(path, maxHistory); e == nil {
			t.Error("Error expected for: " + path)
		}
	}

	f, _ := os.CreateTemp("", "fzf-history")
	f.Close()

	{ // Append lines
		h, _ := NewHistory(f.Name(), maxHistory)
		for i := 0; i < maxHistory+10; i++ {
			h.append("foobar")
		}
	}
	{ // Read lines
		h, _ := NewHistory(f.Name(), maxHistory)
		if len(h.lines) != maxHistory+1 {
			t.Errorf("Expected: %d, actual: %d\n", maxHistory+1, len(h.lines))
		}
		for i := range maxHistory {
			if h.lines[i] != "foobar" {
				t.Error("Expected: foobar, actual: " + h.lines[i])
			}
		}
	}
	{ // Append lines
		h, _ := NewHistory(f.Name(), maxHistory)
		h.append("barfoo")
		h.append("")
		h.append("foobarbaz")
	}
	{ // Read lines again
		h, _ := NewHistory(f.Name(), maxHistory)
		if len(h.lines) != maxHistory+1 {
			t.Errorf("Expected: %d, actual: %d\n", maxHistory+1, len(h.lines))
		}
		compare := func(idx int, exp string) {
			if h.lines[idx] != exp {
				t.Errorf("Expected: %s, actual: %s\n", exp, h.lines[idx])
			}
		}
		compare(maxHistory-3, "foobar")
		compare(maxHistory-2, "barfoo")
		compare(maxHistory-1, "foobarbaz")
	}
}

func TestHistoryPreservesInterveningWrites(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "fzf-history")
	if err != nil {
		t.Fatal(err)
	}
	path := f.Name()
	if _, err := f.WriteString("old\n"); err != nil {
		t.Fatal(err)
	}
	f.Close()

	// Older session opens first
	sessionA, err := NewHistory(path, 3)
	if err != nil {
		t.Fatal(err)
	}

	// Two newer sessions save entries before sessionA finishes
	sessionB, err := NewHistory(path, 3)
	if err != nil {
		t.Fatal(err)
	}
	if err := sessionB.append("one"); err != nil {
		t.Fatal(err)
	}

	sessionC, err := NewHistory(path, 3)
	if err != nil {
		t.Fatal(err)
	}
	if err := sessionC.append("two"); err != nil {
		t.Fatal(err)
	}

	// Older session now appends its entry
	if err := sessionA.append("three"); err != nil {
		t.Fatal(err)
	}

	// Reload and verify intervening entries were preserved
	reloaded, err := NewHistory(path, 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"one", "two", "three", ""}
	if len(reloaded.lines) != len(want) {
		t.Fatalf("Expected %v, got %v", want, reloaded.lines)
	}
	for i := range want {
		if reloaded.lines[i] != want[i] {
			t.Fatalf("Expected %v, got %v", want, reloaded.lines)
		}
	}
}
