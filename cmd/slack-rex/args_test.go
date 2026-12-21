package main

import (
	"flag"
	"io"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		textAfter int
		want      []string
		thread    string
		limit     int
		json      bool
		wantErr   bool
	}{
		{name: "flags first", args: []string{"--thread", "1.0", "#eng", "hi", "there"}, textAfter: 1, want: []string{"#eng", "hi", "there"}, thread: "1.0"},
		{name: "documented draft form", args: []string{"#eng", "--thread", "1.0", "Looks good"}, textAfter: 1, want: []string{"#eng", "Looks good"}, thread: "1.0"},
		{name: "documented read form", args: []string{"#eng", "--limit", "40", "--json"}, textAfter: noText, want: []string{"#eng"}, limit: 40, json: true},
		{name: "documented search form", args: []string{"deploy", "--json"}, textAfter: queryText, want: []string{"deploy"}, json: true},
		{name: "equals form", args: []string{"#eng", "--thread=1.0", "hi"}, textAfter: 1, want: []string{"#eng", "hi"}, thread: "1.0"},
		{name: "flag after text is rejected", args: []string{"#eng", "hi", "--thread", "1.0"}, textAfter: 1, wantErr: true},
		{name: "typo before text is rejected", args: []string{"#eng", "--tread", "1.0", "hi"}, textAfter: 1, wantErr: true},
		{name: "typo in read is rejected", args: []string{"#eng", "--limt", "4"}, textAfter: noText, wantErr: true},
		{name: "literal text after --", args: []string{"#eng", "--", "--json", "is a flag"}, textAfter: 1, want: []string{"#eng", "--json", "is a flag"}},
		{name: "help is never message text", args: []string{"#eng", "--help"}, textAfter: 1, wantErr: true},
		{name: "short help is never message text", args: []string{"#eng", "-h"}, textAfter: 1, wantErr: true},
		{name: "help is never a search term", args: []string{"deploy", "--help"}, textAfter: queryText, wantErr: true},
		{name: "help after text is rejected", args: []string{"#eng", "hi", "--help"}, textAfter: 1, wantErr: true},
		{name: "literal help after --", args: []string{"#eng", "--", "--help"}, textAfter: 1, want: []string{"#eng", "--help"}},
		{name: "text with leading dash", args: []string{"#eng", "- item one"}, textAfter: 1, want: []string{"#eng", "- item one"}},
		{name: "whole message looks like a flag", args: []string{"#eng", "-lol"}, textAfter: 1, want: []string{"#eng", "-lol"}},
		{name: "unknown dash word inside text", args: []string{"#eng", "run", "git", "--amend"}, textAfter: 1, want: []string{"#eng", "run", "git", "--amend"}},
		{name: "emoji -1", args: []string{"#eng", "1.0", "-1"}, textAfter: noText, want: []string{"#eng", "1.0", "-1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := flag.NewFlagSet("test", flag.ContinueOnError)
			fs.SetOutput(io.Discard)
			thread := fs.String("thread", "", "")
			limit := fs.Int("limit", 0, "")
			asJSON := fs.Bool("json", false, "")
			got, err := parseArgs(fs, tt.args, tt.textAfter)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %q", got)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %q err=%v, want %q", got, err, tt.want)
			}
			if *thread != tt.thread || *limit != tt.limit || *asJSON != tt.json {
				t.Fatalf("thread=%q limit=%d json=%v", *thread, *limit, *asJSON)
			}
		})
	}
}

// The Homebrew service runs with keep_alive, so an argument the daemon rejects is a crash loop.
// It must not force auto-update either: that would override the user's setting on every restart.
func TestDaemonAcceptsHomebrewServiceArgs(t *testing.T) {
	re := regexp.MustCompile(`run \[opt_bin/"slack-rex", "daemon"([^\]]*)\]`)
	for _, path := range []string{"../../Formula/slack-rex.rb", "../../scripts/gen-formula.sh"} {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		m := re.FindStringSubmatch(string(raw))
		if m == nil {
			t.Fatalf("%s: service command not found", path)
		}
		var args []string
		for _, a := range strings.Split(m[1], ",") {
			if a = strings.Trim(strings.TrimSpace(a), `"`); a != "" {
				args = append(args, a)
			}
		}
		fs, autoUpdate := daemonFlags(flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		if err := fs.Parse(args); err != nil || *autoUpdate {
			t.Fatalf("%s runs `daemon %s`: err=%v auto-update=%v", path, strings.Join(args, " "), err, *autoUpdate)
		}
	}
	// Services installed from older formulas still pass the flag.
	fs, autoUpdate := daemonFlags(flag.ContinueOnError)
	if err := fs.Parse([]string{"--auto-update"}); err != nil || !*autoUpdate {
		t.Fatalf("--auto-update: err=%v value=%v", err, *autoUpdate)
	}
}
