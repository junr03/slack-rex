# 02: Verify section management operations

**What to build:** Determine which edits Slack accepts and how to tell whether each edit took effect.

**Blocked by:** [01 Discover and retrieve Slack sections](01-retrieve-sections.md)

**Status:** ready-for-agent

- [ ] Verify creation, rename, emoji changes, reordering, sorting, filtering, moves, bulk moves and deletion against sanitized examples. Record gaps explicitly, including restrictions on Starred.
- [ ] Obtain explicit approval before any live mutation. For approved tests, compare the refreshed layout with the expected change and restore the test layout within the approved scope.
- [ ] Test rejected, partially applied and ambiguous responses without automatically repeating a potentially successful write. Distinguish fixture coverage from live verification.
