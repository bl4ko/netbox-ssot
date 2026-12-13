# 3. Orphan cleanup order and safety

## Status

Accepted

## Context

Objects created by netbox-ssot (tag `netbox-ssot`) that no source reports anymore are orphans. Deleting them in the wrong order fails on NetBox dependency errors, and Go map iteration order is random. A failed source run would make all its objects look orphaned.

## Decision

- `OrphanManager.Items` (`internal/netbox/inventory/orphan_manager.go`) tracks managed object IDs per API path; every `Add*` removes the object it sees from the set. Only objects with the netbox-ssot tag are managed.
- `OrphanObjectPriority` is an ordered map (starting at 0) that deletes dependent objects first (VLAN groups, prefixes, VLANs, IP addresses, ... before devices and clusters).
- `cmd/netbox-ssot/main.go` runs orphan cleanup only when every source succeeded.
- Soft delete tags the object `netbox-ssot-orphan` and sets `orphan_last_seen`; hard delete happens after `removeOrphansAfterDays`.
- Hard delete uses `DeleteObject` one object at a time, so one failed delete does not stop the others. `BulkDeleteObjects` (batches of 50 IDs in the NetBox body format `[{"id": 1}, ...]`) is kept but not called.

## Consequences

A new object type must get a slot in `OrphanObjectPriority` after the objects that depend on it.
