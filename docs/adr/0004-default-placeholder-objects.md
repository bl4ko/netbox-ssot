# 4. Default placeholder objects and inventory init order

## Status

Accepted

## Context

NetBox requires a site for every device, and netbox-ssot indexes VLANs by VLAN group and VID. Sources do not always provide a site, a VLAN group, or a cluster. The inventory init functions also build on each other's indexes.

## Decision

- `initDefaultSite` (`internal/netbox/inventory/init_items.go`) creates a default site for hosts without a matching site.
- `CreateDefaultVlanGroupForVlan` (`internal/netbox/inventory/helpers.go`) creates a site-scoped default VLAN group; `initVlans` moves existing NetBox VLANs without a group into it so the `vlansIndexByVlanGroupIDAndVID` index works.
- oVirt uses the datacenter name as the default VLAN group when no `vlanGroupRelations` match (`syncNetworks` in `internal/source/ovirt/ovirt_sync.go`), so networks with the same name or VID in different datacenters stay apart without renaming them.
- VMware hosts without a cluster get a hypothetical cluster (`createHypotheticalCluster` in `internal/source/vmware/vmware_sync.go`, issue #141).
- `NetboxInventory.Init` (`internal/netbox/inventory/inventory.go`) runs the init functions in a fixed order: custom fields and tags first, then tenancy, sites, the default site, and the objects that reference them.

## Consequences

New init functions must be placed after the indexes they read. The placeholder objects are managed by netbox-ssot and take part in orphan cleanup.
