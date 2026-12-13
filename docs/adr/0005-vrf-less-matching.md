# 5. Match IP addresses and prefixes across VRFs when the source has no VRF

## Status

Accepted

## Context

Most sources do not report a VRF. Users often assign VRFs to IP addresses and prefixes by hand in NetBox. The IP address and prefix indexes include the VRF ID (`vrf<ID>/<address>`, VRF 0 = global table) to avoid collisions between VRFs.

## Decision

When the source VRF is nil, `AddIPAddress` and `AddPrefix` (`internal/netbox/inventory/add_items.go`) first look the object up in any VRF (`findIPAddressAcrossVRFs`, `findPrefixAcrossVRFs` in `internal/netbox/inventory/helpers.go`) and update that object. A source that sets a VRF (through `ipVrfRelations`, `common.MatchIPToVRF`) matches only in that VRF.

## Consequences

A manual VRF assignment survives the sync and no duplicate is created in the global table. If the same address exists in several VRFs and the source has no VRF, the first match is updated.
