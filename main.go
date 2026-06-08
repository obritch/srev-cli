package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const usageText = `usage: srev [flags] [text ...]

Reverse text rune by rune or word by word.

Flags:
  --mode string   unit to reverse: runes or words (default "runes")
  --quiet         do not print the trailing newline
  -h, --help      show this message

Examples:
  srev alpha-beta
  srev --mode words "alpha beta gamma"
  printf 'one two' | srev --mode words
`

// run executes srev and returns the process exit code.
// Keeping the logic here makes the command easy to test.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("srev", flag.ContinueOnError)
	flags.SetOutput(stderr)

	modeFlag := flags.String("mode", string(ModeRunes), "unit to reverse: runes or words")
	quiet := flags.Bool("quiet", false, "do not print the trailing newline")
	flags.Usage = func() { fmt.Fprint(stderr, usageText) }

	if err := flags.Parse(args); err != nil {
		return 2
	}

	mode, err := ParseMode(*modeFlag)
	if err != nil {
		fmt.Fprintf(stderr, "srev: %v\n", err)
		return 2
	}

	text := strings.Join(flags.Args(), " ")
	if text == "" {
		data, err := io.ReadAll(stdin)
		if err != nil {
			fmt.Fprintf(stderr, "srev: read input: %v\n", err)
			return 1
		}
		text = string(data)
	}
	text = strings.TrimRight(text, "\r\n")

	result := Reverse(text, mode)
	if *quiet {
		fmt.Fprint(stdout, result)
		return 0
	}
	fmt.Fprintln(stdout, result)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
