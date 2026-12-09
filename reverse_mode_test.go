package main

import "testing"

func TestParseModeRejectsUnknown(t *testing.T) {
	if _, err := ParseMode("bytes"); err == nil {
		t.Fatal("expected an error for an unknown mode")
	}
}

func TestParseModeTrimsInput(t *testing.T) {
	mode, err := ParseMode("  Words  ")
	if err != nil {
		t.Fatalf("ParseMode returned error: %v", err)
	}
	if mode != ModeWords {
		t.Fatalf("mode = %q, want %q", mode, ModeWords)
	}
}
