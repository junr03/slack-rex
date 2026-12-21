# Gemini Code Assist Style Guide — `slack-rex`

Review pull requests against `.github/REVIEW_GUIDELINES.md`. Keep feedback concise, actionable, and focused on real bugs, security regressions, races, and violated invariants (skip minor style nitpicks already handled by `gofmt`).

## High-Priority Checks
1. **Branching & Secrets:**
   - Feature/fix PRs should target `develop` (not `main`).
   - Flag any real Slack credentials (`xoxc-`, `xoxd-`, `xoxb-`) or private workspace data outside obviously fake test fixtures.
2. **Auth & Keychain (`internal/auth`):**
   - `SLACK_REX_HOME` must use a scoped Keychain service name (`KeychainServiceForHome`), never the shared `"slack-rex"` service.
   - Secrets must never appear in `exec.Command` arguments (use `security -i` stdin).
   - Keychain write errors must fail visibly, never silently downgrade to plaintext files.
3. **Daemon RPC & Socket Security (`internal/daemon`, `internal/rpc`, `internal/config`):**
   - `agent.sock` (`agentAllowedMethods`) must remain read + local draft staging only (never `send`, `edit`, `delete`, `react`, `upload`, `download`, `config_set`, `cloud_sync`, `shutdown`).
   - File/socket permissions must remain `0700`/`0600` with atomic `os.CreateTemp` writes and peer UID verification.
   - `cloud_sync` RPC must stay confined to `cloud_sync_dir`; `DownloadFile` must remain size-capped and URL-hash cached.
4. **Terminal, Media & Handoff Safety (`internal/termtext`, `internal/rex`, `internal/tui`, `internal/notify`, `internal/mcp`, `cmd/slack-rex`):**
   - Untrusted Slack strings must pass through `termtext.Sanitize` *before* styling or `LookupEmoji` (do not strip trusted Kitty placeholder glyphs returned by `LookupEmoji`).
   - `rex.Hyperlink` must only emit `http`, `https`, or `mailto` URLs free of control bytes.
   - `rex.Open` must only auto-open allowlisted safe preview extensions and reject leading `-` targets.
5. **SQLite & Concurrency (`internal/store`, `internal/daemon`, `internal/tui`):**
   - **SQLite deadlock check:** Never run `s.db.Query`/`QueryRow` while another `*sql.Rows` is still open (`SetMaxOpenConns(1)`).
   - **Bubble Tea race check:** Capture `Model` fields (like `m.activeTeam`) before returning `tea.Cmd` closures.
   - **Daemon race check:** Guard reads/writes of `d.cfg` and `d.workspaces` with `d.mu`.
6. **Privacy & Cross-Platform:**
   - `auto` semantic search must remain local Ollama only; never put API keys in URL query strings.
   - Keep `CGO_ENABLED=0` and ensure clean builds on both `darwin` and `linux`.
