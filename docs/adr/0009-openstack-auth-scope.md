# 9. OpenStack authentication scope resolution

## Status

Accepted

## Context

Keystone accepts domains and projects by ID or by name. Gophercloud v2 rejects a scope that combines a project ID with domain fields. Some installations pass the domain ID as `id|<id>` in the domain name field (same convention as the MH WHMCS module).

## Decision

`resolveDomainConfig` (`internal/source/openstack/openstack.go`):

- An `id|` prefix in `domainName` becomes `domainID`, unless `domainID` is set.
- No domain at all falls back to `Default`.
- An ID always clears the matching name.
- The project domain inherits the user domain; the user domain ID is inherited only when neither project domain field is set.

`Init` sends a project ID alone in the scope, and a project name together with its domain.

## Consequences

Tests in `internal/source/openstack/openstack_init_test.go` pin these precedence rules.
