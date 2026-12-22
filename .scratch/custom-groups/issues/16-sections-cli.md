# 16: Manage sections through the CLI

**What to build:** Inspect and organize a workspace’s sidebar from the terminal using the same operations as the interactive client.

**Blocked by:** [05 Apply section edits reliably](05-reliable-edits.md)

**Status:** ready-for-agent

- [ ] List sections and members. Test creation, rename, emoji changes, reordering, sorting, filtering, individual moves, bulk moves and deletion against a simulated workspace.
- [ ] Resolve targets unambiguously and reject cross-workspace moves. Require confirmation with the affected count for deletion and protect Starred.
- [ ] Verify that offline reads use cached data and failed or ambiguous writes return actionable output and a nonzero exit status.
