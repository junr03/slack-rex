# 01: Discover and retrieve Slack sections

**What to build:** Read the signed-in user’s sidebar for one workspace without changing it. Establish what Slack actually returns before relying on undocumented behavior.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] Compare a read-only response with the visible sidebar. Record support for section identity, type, order, names, emoji, membership, sorting and filters, including fields Slack omits.
- [ ] Distinguish an empty layout from unsupported access, a temporary error and an unexpected response.
- [ ] Replay sanitized examples in automated tests, including empty sections and unknown fields. Exclude credentials, personal names and real workspace data.
