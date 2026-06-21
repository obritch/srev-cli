package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunReversesArguments(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"alpha-beta"}, strings.NewReader(""), &out, &out)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if got := out.String(); got != "ateb-ahpla\n" {
		t.Fatalf("output = %q", got)
	}
}

func TestRunWordsMode(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--mode", "words", "alpha", "beta"}, strings.NewReader(""), &out, &out)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if got := out.String(); got != "beta alpha\n" {
		t.Fatalf("output = %q", got)
	}
}

func TestRunReadsStdin(t *testing.T) {
	var out bytes.Buffer
	code := run(nil, strings.NewReader("one two\n"), &out, &out)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if got := out.String(); got != "owt eno\n" {
		t.Fatalf("output = %q", got)
	}
}

func TestRunQuiet(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--quiet", "abc"}, strings.NewReader(""), &out, &out)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if got := out.String(); got != "cba" {
		t.Fatalf("output = %q", got)
	}
}

func TestRunBadMode(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--mode", "bytes", "abc"}, strings.NewReader(""), &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "unknown mode") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
