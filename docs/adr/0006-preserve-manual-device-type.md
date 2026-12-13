# 6. Preserve a manually set device type

## Status

Accepted

## Context

Some sources, for example Proxmox, do not expose the hardware manufacturer and model, so netbox-ssot uses generic defaults. Users then set the correct device type in NetBox by hand, and the next sync would overwrite it.

## Decision

`initTags` creates an ignore-device-type tag (`NetboxInventory.IgnoreDeviceTypeTag`). In `AddDevice` (`internal/netbox/inventory/add_items.go`), when the existing device has that tag and a different device type, the existing type is kept and the tag stays on the device. The Proxmox source adds the tag to its nodes (`internal/source/proxmox/proxmox_sync.go`).

## Consequences

A user can override the device type of any synced device by adding the tag. Proxmox device types stay generic until its API exposes hardware data.
