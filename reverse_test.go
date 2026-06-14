package main

import "testing"

func TestReverseRunes(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"single", "a", "a"},
		{"ascii", "alpha-beta", "ateb-ahpla"},
		{"accented", "h\u00e9llo", "oll\u00e9h"},
		{"japanese", "\u65e5\u672c\u8a9e", "\u8a9e\u672c\u65e5"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ReverseRunes(tc.in); got != tc.want {
				t.Fatalf("ReverseRunes(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestReverseWords(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"one", "one"},
		{"alpha beta gamma", "gamma beta alpha"},
		{"  one   two  ", "two one"},
	}
	for _, tc := range cases {
		if got := ReverseWords(tc.in); got != tc.want {
			t.Fatalf("ReverseWords(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestReverseEachWord(t *testing.T) {
	got := ReverseEachWord("alpha beta")
	want := "ahpla ateb"
	if got != want {
		t.Fatalf("ReverseEachWord = %q, want %q", got, want)
	}
}

func TestParseMode(t *testing.T) {
	for _, raw := range []string{"", "runes", "RUNES", " words "} {
		if _, err := ParseMode(raw); err != nil {
			t.Fatalf("ParseMode(%q) returned error: %v", raw, err)
		}
	}
	if _, err := ParseMode("bytes"); err == nil {
		t.Fatal("ParseMode on an unknown mode should fail")
	}
}

func TestReverseDispatch(t *testing.T) {
	if got := Reverse("one two", ModeWords); got != "two one" {
		t.Fatalf("words mode = %q", got)
	}
	if got := Reverse("ab", ModeRunes); got != "ba" {
		t.Fatalf("runes mode = %q", got)
	}
}
