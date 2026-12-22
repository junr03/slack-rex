# Slack sidebar custom sections

People can open Slack Rex, find their existing personal Slack sections, and
reorganize them without switching clients. The first release includes both
reading and editing sections. Slack is authoritative for each workspace.

## Navigation

- Keep the configured startup mode and the Unreads Only default. Keep the
  unified activity feed in Unreads Only and use `u` to switch modes.
- In All, show collapsible workspace headers in the combined view and omit
  them for a single workspace. Keep identically named sections separate.
  Remember section and workspace collapse choices locally across restarts.
- Each conversation has one home, including channels, DMs, group DMs and
  apps. In All, show unread, mention and draft indicators in place. Collapsed
  headers summarize unread and mention counts, respecting mutes.
- List unread followed threads separately under Threads in All. Selecting
  one opens its parent conversation and focuses the existing thread pane.
- Honor Slack's section order, emoji, sorting and filters. Custom membership
  takes precedence over Older. Keep empty custom sections visible in All.
  Respect section visibility settings for muted conversations.
- Search section names and conversations, including muted conversations.
  Keep matching rows in their hierarchy, expand matches temporarily and
  restore collapse choices on cancellation. On navigation, reveal the
  selected conversation, expanding ancestors and scrolling as needed.

## Management

- Support creation, renaming, emoji changes, section reordering, sorting,
  filtering, deletion and individual or bulk moves through the TUI, CLI and
  MCP. Share the same operations across clients.
- Make headers keyboard accessible. Offer contextual keyboard and mouse
  actions. Sidebar drag and drop is outside the first release.
- Allow moves between custom sections, Starred and default homes within
  one workspace. Identify the destination workspace and reject cross-workspace
  moves. Protect Starred from renaming and deletion.
- Follow a moved selection to its destination. Preserve the open timeline,
  thread and draft. Confirm deletion with the affected conversation count.
  Return conversations to their default homes without leaving, archiving
  or deleting them.
- Allow MCP reads by default. Enforce independent edit and send permissions
  in the daemon. See [the permission decision](../../docs/adr/0002-section-edit-permission.md).

## Synchronization

Refresh on startup and reconnect, consume relevant events when available,
and periodically reconcile with Slack. Surface write errors. Reconcile
uncertain outcomes before retrying. Offline, show cached sections and
disable edits without queuing them. Preserve the existing sidebar in each
unsupported workspace independently. See [the synchronization decision](../../docs/adr/0001-slack-sidebar-sections.md).

## Delivery and verification

1. Verify Slack's section API contract with read-only discovery first.
   Obtain explicit approval before live mutations. Implement the client
   with sanitized fixtures and tests for supported operations and errors.
2. Add persistence, synchronization and daemon operations. Test reconnects,
   ambiguous writes, offline reads and mixed workspace capabilities.
3. Render the hierarchy and implement navigation. Test duplicate names
   across workspaces, collapsed counts, search restoration and thread focus.
4. Add interactive editing and bulk operations. Test selection continuity,
   workspace boundaries and deletion confirmation.
5. Expose CLI and MCP management. Test all combinations of section edit
   and message send permissions, including direct daemon requests.

Each step is a separate reviewable PR. All five belong to the first release.

## Implementation tickets

| Planned PR | Ticket | Blocked by |
| --- | --- | --- |
| 1 | [01 Discover and retrieve Slack sections](issues/01-retrieve-sections.md) | None |
| 1 | [02 Verify section management operations](issues/02-verify-mutations.md) | 01 |
| 2 | [03 Cache sections per workspace](issues/03-cache-sections.md) | 01 |
| 2 | [04 Synchronize external section changes](issues/04-sync-sections.md) | 03 |
| 2 | [05 Apply section edits reliably](issues/05-reliable-edits.md) | 02, 03 |
| 3 | [06 Render custom sections in All mode](issues/06-render-sections.md) | 03 |
| 3 | [07 Group sections by workspace](issues/07-workspace-hierarchy.md) | 06 |
| 3 | [08 Navigate and collapse sections](issues/08-navigate-sections.md) | 07 |
| 3 | [09 Respect section sorting and filtering](issues/09-section-preferences.md) | 06 |
| 3 | [10 Search within the sidebar hierarchy](issues/10-search-hierarchy.md) | 08, 09 |
| 3 | [11 Group unread threads in All mode](issues/11-unread-threads.md) | 06 |
| 4 | [12 Create and edit custom sections](issues/12-edit-sections.md) | 05, 08 |
| 4 | [13 Move conversations between sections](issues/13-move-conversations.md) | 05, 08 |
| 4 | [14 Manage multiple conversations at once](issues/14-bulk-moves.md) | 13 |
| 4 | [15 Reorder, configure and delete sections](issues/15-configure-sections.md) | 09, 12 |
| 5 | [16 Manage sections through the CLI](issues/16-sections-cli.md) | 05 |
| 5 | [17 Expose section management through MCP](issues/17-sections-mcp.md) | 05 |
