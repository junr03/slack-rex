package main

import (
	"reflect"
	"testing"
)

func TestAgentModeOnlyAllowsReadingAndDrafting(t *testing.T) {
	for _, cmd := range []string{"send", "reply", "react", "upload", "mute", "auth", "daemon", "service", "cloud", "update", "zen", "sync", "tui", "rex-install"} {
		if agentCommands[cmd] {
			t.Errorf("%s must not be available to agents", cmd)
		}
	}
	for _, cmd := range []string{"read", "search", "draft"} { // the handoff brief tells agents to use these
		if !agentCommands[cmd] {
			t.Errorf("%s should be available to agents", cmd)
		}
	}
	for value, want := range map[string]bool{"1": true, "true": true, "0": false, "": false} {
		t.Setenv(agentModeEnv, value)
		if agentMode() != want {
			t.Errorf("%s=%q: agentMode() = %v", agentModeEnv, value, !want)
		}
	}
	if got := envWithoutAgentMode([]string{"A=1", agentModeEnv + "=1"}); !reflect.DeepEqual(got, []string{"A=1"}) {
		t.Errorf("env = %v", got)
	}
}
