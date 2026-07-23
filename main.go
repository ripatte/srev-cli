package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const usageText = `srev - reverse words or runes in a string

usage:
  srev [--mode runes|words] [text ...]
  printf 'alpha beta' | srev --mode words

flags:
  --mode   reversal unit, one of runes (default) or words

When no text arguments are given the input is read from stdin.`

// splitArgs separates mode flags from positional text so the flag may appear
// before or after the text, as in `srev alpha-beta --mode words`.
func splitArgs(args []string) (flags, positional []string) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--mode" || arg == "-mode":
			if i+1 < len(args) {
				flags = append(flags, arg, args[i+1])
				i++
			}
		case strings.HasPrefix(arg, "--mode=") || strings.HasPrefix(arg, "-mode="):
			flags = append(flags, arg)
		case arg == "--":
			positional = append(positional, args[i+1:]...)
			return flags, positional
		default:
			positional = append(positional, arg)
		}
	}
	return flags, positional
}

// run executes one CLI invocation and returns the process exit code: 0 on
// success, 1 for I/O failures, 2 for usage errors.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags, positional := splitArgs(args)
	fs := flag.NewFlagSet("srev", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprintln(stderr, usageText) }
	modeRaw := fs.String("mode", string(ModeRunes), "reversal unit: runes or words")
	if err := fs.Parse(flags); err != nil {
		return 2
	}
	mode, err := ParseMode(*modeRaw)
	if err != nil {
		fmt.Fprintf(stderr, "srev: %v\n", err)
		return 2
	}
	input := strings.Join(positional, " ")
	if strings.TrimSpace(input) == "" {
		data, err := io.ReadAll(stdin)
		if err != nil {
			fmt.Fprintf(stderr, "srev: read stdin: %v\n", err)
			return 1
		}
		input = strings.TrimRight(string(data), "\r\n")
	}
	out, err := Reverse(input, mode)
	if err != nil {
		fmt.Fprintf(stderr, "srev: %v\n", err)
		return 2
	}
	fmt.Fprintln(stdout, out)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
