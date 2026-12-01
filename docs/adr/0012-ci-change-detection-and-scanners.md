# 12. CI change detection and scanner settings

## Status

Accepted

## Context

The Go test job is a required check. GitHub never reports a required check when a workflow is skipped by a `paths` filter, so the pull request would wait forever. Trivy database downloads from GHCR are rate limited. The OSV-Scanner SARIF upload needs `actions: read` (github/codeql-action issue #2117).

## Decision

- `.github/workflows/ci.yml` always runs and uses `tj-actions/changed-files` to skip the Go and image steps when no Go or Docker file changed.
- Trivy reads its databases from the `public.ecr.aws/aquasecurity` mirrors.
- `.github/workflows/osv-scanner.yml` grants `actions: read` and `security-events: write`.
- `goconst` stays disabled in `.golangci.yml`: it is too noisy for test data and type-specific status labels.
- The link checker (`.lychee.toml`) excludes `cisco.com`, which blocks automated requests.

## Consequences

The CI job reports success quickly on non-Go changes. The step conditions must list every path that affects the build.
