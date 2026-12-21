package main

import (
	"flag"
	"fmt"
	"regexp"
	"strings"
)

// Values for parseArgs' textAfter besides a positional count.
const (
	noText    = -1 // no free text: every flag-like argument is a flag
	queryText = -2 // search query: known flags may appear anywhere, anything else is text
)

var reFlagLike = regexp.MustCompile(`^--?[A-Za-z][A-Za-z0-9-]*(=.*)?$`)

// parseArgs parses args like fs.Parse, but also accepts flags after positional arguments
// (`read '#eng' --limit 40`), where the flag package would silently treat them as text.
//
// textAfter is how many positionals precede free message text. Flags are accepted up to where
// the text starts. A flag after that is an error rather than being posted as part of the
// message; "--" before the text makes everything that follows literal.
func parseArgs(fs *flag.FlagSet, args []string, textAfter int) ([]string, error) {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		inText := textAfter >= 0 && len(pos) > textAfter
		if a == "--" && !inText {
			pos = append(pos, args[i+1:]...)
			break
		}
		if !reFlagLike.MatchString(a) {
			pos = append(pos, a)
			continue
		}
		name, _, hasValue := strings.Cut(strings.TrimLeft(a, "-"), "=")
		def := fs.Lookup(name)
		// The flag package handles -h/--help itself, so Lookup doesn't know them.
		isHelp := def == nil && (name == "h" || name == "help")
		if inText {
			if def != nil || isHelp {
				return nil, fmt.Errorf("%s must come before the message text (or put -- before the text to include it literally)", a)
			}
			pos = append(pos, a)
			continue
		}
		if isHelp {
			flags = append(flags, a) // fs.Parse prints usage
			break
		}
		if def == nil {
			atText := textAfter >= 0 && len(pos) == textAfter
			if (textAfter == queryText && len(pos) > 0) || (atText && i == len(args)-1) {
				pos = append(pos, a) // e.g. a whole message that happens to be "-lol"
				continue
			}
			flags = append(flags, a) // let fs.Parse report it
			break
		}
		flags = append(flags, a)
		if b, ok := def.Value.(interface{ IsBoolFlag() bool }); (!ok || !b.IsBoolFlag()) && !hasValue && i+1 < len(args) {
			i++
			flags = append(flags, args[i])
		}
	}
	return pos, fs.Parse(flags)
}

func mustParseArgs(fs *flag.FlagSet, args []string, textAfter int) []string {
	pos, err := parseArgs(fs, args, textAfter)
	if err != nil {
		fatal(err)
	}
	return pos
}
