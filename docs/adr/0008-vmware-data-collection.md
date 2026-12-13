# 8. VMware data collection paths

## Status

Accepted

## Context

govmomi's container view returns most managed objects and their relations, but not vSphere tags (govmomi issue #1825) and not the datacenter-to-cluster relation. vCenter user names often contain a backslash (`DOMAIN\user`).

## Decision

In `internal/source/vmware/vmware.go`:

- The user name and password are escaped with `url.PathEscape` before they go into the SDK URL.
- Custom CA certificates are set on the SOAP client as described in govmomi issue #1200.
- `CreateClusterDataCenterRelation` traverses the inventory tree with `find.Finder` per datacenter; when `ClusterComputeResourceList` fails it falls back to `ComputeResourceList` for standalone hosts.
- `CreateObjectTagsRelation` reads tags through the vSphere REST API.
- Custom field keys are mapped to names with the CustomFieldsManager, because VM custom values only carry the key.

## Consequences

The VMware user needs REST API access for tags. Standalone hosts are handled as single-host compute resources.
