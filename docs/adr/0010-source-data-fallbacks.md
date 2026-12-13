# 10. Fallbacks for source data gaps

## Status

Accepted

## Context

Several source APIs leave out data that NetBox needs.

## Decision

- Hetzner Cloud returns the server's IPv6 /64 network (`2a01:4f8:x:y::`); netbox-ssot appends `1` to record the host address (`internal/source/hetznercloud/hetznercloud_sync.go`).
- DNAC does not return the interfaces of some devices (usually access points) from `/interface`; `syncMissingDevicePrimaryIPs` (`internal/source/dnac/dnac_sync.go`) creates a management interface and sets the management IP as primary IP for them.
- oVirt guest-agent reported devices are matched to the VM NICs by MAC address; NICs without a match (no guest agent) are created from the NIC data (`syncVMInterfaces`, `vmNicData` in `internal/source/ovirt/ovirt_sync.go`).
- A standalone Proxmox node has an empty cluster name; the source name is used as the cluster name (`internal/source/proxmox/proxmox_sync.go`).
- F5 BIG-IP VIPs are recorded as host addresses (/32 or /128) and assigned to the VM or device that owns the source hostname IP, looked up as VM first and as device second (`internal/source/f5/f5_sync.go`).

## Consequences

The derived values are guesses; a source that later exposes the real data should replace the fallback.
