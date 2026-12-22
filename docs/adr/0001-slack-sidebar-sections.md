# Use Slack as the source of truth for custom sections

People should see the same section layout in Slack Rex and Slack Desktop, including edits made in either client. We accept the risk that Slack’s undocumented section APIs may change and isolate them in the Slack client so a failure leaves the rest of the sidebar usable. Slack owns membership, ordering, and shared display preferences, while Slack Rex remembers which sections are collapsed locally.

Offline, the last known layout remains available for viewing. Edits require connectivity because replaying queued changes could overwrite newer edits from another client. If a request may have succeeded, refresh the affected workspace before retrying to avoid duplicating a change.
