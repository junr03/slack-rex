# 05: Apply section edits reliably

**What to build:** Apply a requested edit to the intended workspace and report what Slack actually accepted.

**Blocked by:** [02 Verify section management operations](02-verify-mutations.md), [03 Cache sections per workspace](03-cache-sections.md)

**Status:** ready-for-agent

- [ ] Successful edits update the shared layout and survive restart. Show rejected writes to the caller without leaving a false success in the cache.
- [ ] Reject offline changes immediately. Verify that reconnecting sends no queued edits.
- [ ] Simulate a dropped response after Slack creates a section. Reconcile before retrying, avoiding duplicate creation. Report unresolved outcomes and partial failures.
