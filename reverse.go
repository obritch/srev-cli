// Package main holds the building blocks for srev, a tiny command line
// tool that reverses text either rune by rune or word by word.
package main

import (
	"fmt"
	"strings"
)

// Mode names the unit that srev flips around.
type Mode string

const (
	// ModeRunes reverses the whole input rune by rune.
	ModeRunes Mode = "runes"
	// ModeWords reverses the order of whitespace separated words.
	ModeWords Mode = "words"
)

// ParseMode turns a user supplied flag value into a Mode.
// An empty value falls back to ModeRunes so the flag stays optional.
func ParseMode(raw string) (Mode, error) {
	value := strings.ToLower(strings.TrimSpace(raw))
	switch value {
	case "", string(ModeRunes):
		return ModeRunes, nil
	case string(ModeWords):
		return ModeWords, nil
	default:
		return "", fmt.Errorf("unknown mode %q: want %q or %q", raw, ModeRunes, ModeWords)
	}
}

// ReverseRunes returns s with its runes in the opposite order.
// Working on []rune keeps multi byte characters intact.
func ReverseRunes(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Words splits s on runs of whitespace and drops empty fields.
func Words(s string) []string {
	return strings.Fields(s)
}

// ReverseWords returns the words of s in reverse order, joined by single spaces.
func ReverseWords(s string) string {
	words := Words(s)
	for i, j := 0, len(words)-1; i < j; i, j = i+1, j-1 {
		words[i], words[j] = words[j], words[i]
	}
	return strings.Join(words, " ")
}

// ReverseEachWord reverses the runes inside every word and keeps word order.
func ReverseEachWord(s string) string {
	words := Words(s)
	for i, word := range words {
		words[i] = ReverseRunes(word)
	}
	return strings.Join(words, " ")
}

// Reverse dispatches to the helper that matches mode.
func Reverse(s string, mode Mode) string {
	switch mode {
	case ModeWords:
		return ReverseWords(s)
	default:
		return ReverseRunes(s)
	}
}
