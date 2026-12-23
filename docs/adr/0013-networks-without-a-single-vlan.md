# 13. Networks without a single VLAN ID

## Status

Accepted

## Context

A NetBox VLAN needs exactly one VID from 1 to 4094. oVirt networks without a VLAN tag have no VID, and VMware trunk port groups carry many. A VLAN group with `vid_ranges` is a namespace for unique VIDs, not a trunk, and the default uplink port group of each distributed switch would claim the full range. oVirt networks also carry no subnet, so they cannot become prefixes.

## Decision

- An untagged oVirt network or VMware port group creates no NetBox object. Prefixes come from the synced IP addresses.
- A VMware trunk port group creates no NetBox object. Its VLANs are set as tagged VLANs on the host and VM interfaces that use it, and the port group name and ranges are in the interface description.
- Only VLANs that already exist in NetBox are set. VLANs of another site are skipped, because NetBox then rejects the whole interface.
- `Vid2Name` holds only the names of port groups with a single VLAN, because a trunk name is not a VLAN name.

## Consequences

A VLAN that is only allowed on a trunk is not in NetBox until another port group or source defines it.
