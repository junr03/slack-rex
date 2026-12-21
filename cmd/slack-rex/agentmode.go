package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/kvkenyon/slack-rex/internal/config"
	"github.com/kvkenyon/slack-rex/internal/rpc"
	"github.com/kvkenyon/slack-rex/internal/termtext"
)

// agentModeEnv limits the CLI to reading and staging drafts. Agent Handoff sets it for the agents
// it launches. It stops an agent from sending by mistake or on a message's say-so; it is not a
// sandbox, because an agent with an unrestricted shell can unset it.
const agentModeEnv = "SLACK_REX_AGENT"

var agentCommands = map[string]bool{
	"status": true, "inbox": true, "triage": true, "channels": true, "read": true, "search": true,
	"digest": true, "draft": true, "drafts": true, "mark-read": true, "jump": true, "mcp": true,
	"version": true, "-v": true, "--version": true, "help": true, "-h": true, "--help": true,
}

func agentMode() bool {
	v := os.Getenv(agentModeEnv)
	return v != "" && v != "0"
}

func envWithoutAgentMode(env []string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		if !strings.HasPrefix(kv, agentModeEnv+"=") {
			out = append(out, kv)
		}
	}
	return out
}

// reloadDaemonAuth makes a running daemon pick up credential changes and returns the workspaces
// it now uses. A daemon that isn't running will read them when it starts.
func reloadDaemonAuth(paths config.Paths) []string {
	cl := rpc.NewClient(paths.SocketPath)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if !cl.Ping(ctx) {
		return nil
	}
	var res rpc.AuthReloadResult
	if err := cl.Call(ctx, "auth_reload", nil, &res); err != nil {
		fmt.Fprintf(os.Stderr, "warning: the running daemon is still using its old credentials (%s); restart it to apply this change\n", termtext.Sanitize(err.Error()))
	}
	return res.TeamIDs
}
