# 11. FMC API client retries and token refresh

## Status

Accepted

## Context

The Cisco FMC API rate limits clients, expires access tokens, and cancels the response body together with the request context.

## Decision

In `internal/source/fmc/client/api.go`:

- `MakeRequest` retries with exponential backoff up to `maxRetries` and creates a new timeout context for each attempt.
- On HTTP 429 it sleeps one minute, because FMC allows 120 requests per minute.
- On HTTP 401 it re-authenticates once and retries at once; a second 401 is returned as an error.
- `makeRequestOnce` reads the full body before its context is canceled and closes it right away.

## Consequences

A long FMC sync survives token expiry. Callers get the body as bytes, never a live `resp.Body`.
