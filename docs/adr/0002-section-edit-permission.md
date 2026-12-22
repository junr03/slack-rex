# Authorize section edits independently of message sending

An agent organizing a sidebar needs no authority to send messages or react to them. MCP exposes section reads by default and requires a separate `--allow-section-edits` permission for mutations. The daemon must enforce that boundary so enabling either permission alone grants only the requested capability.
