# 03: Cache sections per workspace

**What to build:** Reopen Slack Rex offline and see the last successfully retrieved layout for each connected workspace.

**Blocked by:** [01 Discover and retrieve Slack sections](01-retrieve-sections.md)

**Status:** ready-for-agent

- [ ] Starting online saves the layout, including empty sections and preferences. Restarting offline restores it without permitting edits.
- [ ] Test two workspaces with matching section names and overlapping conversation IDs. Neither layout leaks into the other.
- [ ] An unsupported workspace retains its existing sidebar. A failed refresh preserves the last good cache, while a successful empty result clears obsolete sections.
