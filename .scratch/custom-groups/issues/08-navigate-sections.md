# 08: Navigate and collapse sections

**What to build:** Reach every header with the keyboard or mouse, reopen collapsed groups and see pending activity at a glance.

**Blocked by:** [07 Group sections by workspace](07-workspace-hierarchy.md)

**Status:** ready-for-agent

- [ ] Expand and collapse workspace and section headers using either input method, including empty sections. Header actions never open an unrelated conversation.
- [ ] Remember collapse choices locally across restarts and workspace switches. Renaming a section preserves its state.
- [ ] Test collapsed header totals for unread messages and mentions, respecting mute preferences and avoiding double counting across nested headers.
- [ ] Navigating to a conversation through history or an agent command expands its ancestors and scrolls it into view.
