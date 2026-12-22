# 14: Manage multiple conversations at once

**What to build:** Select several conversations in a workspace and move them together.

**Blocked by:** [13 Move conversations between sections](13-move-conversations.md)

**Status:** ready-for-agent

- [ ] Review the selection count and destination workspace before applying a move. Cancelling leaves membership unchanged.
- [ ] Reject mixed-workspace selections or destinations before sending any request.
- [ ] Test a partial failure. Refresh membership, report which moves failed and avoid repeating successful moves. Preserve the active discussion.
