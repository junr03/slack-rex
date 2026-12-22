# 17: Expose section management through MCP

**What to build:** Let agents inspect sections by default and organize them only when explicitly authorized.

**Blocked by:** [05 Apply section edits reliably](05-reliable-edits.md)

**Status:** ready-for-agent

- [ ] Expose section and membership reads by default. Hide and reject edit operations unless the independent section edit permission is enabled.
- [ ] With permission, test creation, rename, emoji changes, reordering, sorting, filtering, single and bulk moves, and deletion with explicit confirmation of the affected count.
- [ ] Test all four combinations of edit and send permissions through MCP and direct daemon requests. Editing alone cannot send or react, and sending alone cannot edit sections.
- [ ] Verify that agent requests respect workspace boundaries, offline restrictions and Starred protections.
