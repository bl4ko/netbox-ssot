# 2. Source priority, ARP entries, and tag merging in diffs

## Status

Accepted

## Context

The same NetBox object can be reported by several sources, and by ARP tables as well as by inventory APIs. Users also add their own tags and values in NetBox that a sync must not erase.

## Decision

In `internal/utils/diff_map.go`:

- `hasPriorityOver` decides whether the new object's values win. A non-ARP IP address (custom field `arp_entry` false or unset) always wins over an ARP entry. Otherwise the source with the lower index in `netbox.sourcePriority` (custom field `source`) wins; a source not in the list has the lowest priority, and equal priority lets the new object win.
- If the new object has no priority, the existing values are kept.
- With `resetFields=false`, an empty field in the new object is not sent (omitempty semantics); with `resetFields=true`, it resets the NetBox value.
- `mergeTagSlices` keeps every existing tag whose name does not start with `Source: ` and replaces the source-managed tags with the new set, sorted by ID for a deterministic patch.

## Consequences

The `source` and `arp_entry` custom fields must be set on every synced object for priority to work. Renaming the `Source: ` tag prefix would make the sync drop user tags.
