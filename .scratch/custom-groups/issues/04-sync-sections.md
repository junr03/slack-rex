# 04: Synchronize external section changes

**What to build:** See changes made in Slack Desktop without restarting Slack Rex.

**Blocked by:** [03 Cache sections per workspace](03-cache-sections.md)

**Status:** ready-for-agent

- [ ] Refresh on startup and reconnect. Consume relevant events when available and periodically reconcile even if no event arrives.
- [ ] Test external renames, moves, reordering and deletion. The latest layout survives restart without duplicate rows or stale membership.
- [ ] Simulate a delayed response and a disconnected workspace. Older data cannot undo a newer refresh, and healthy workspaces keep updating.
