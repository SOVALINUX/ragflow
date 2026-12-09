# Debt: RAGFlow runs with `ALLOW_ANY_HOST=true`

**Added:** 2026-12-04 · **Area:** local RAGFlow deployment · **Severity:** security (POC-acceptable, not production-acceptable)

## What
`docker/docker-compose.override.yml` sets `ALLOW_ANY_HOST=true` on the `ragflow-cpu` container.

## Why
Embeddings go to the corporate DIAL gateway (`ai-proxy.lab.epam.com`), which resolves to a private IP (10.74.74.202, VPN). RAGFlow's SSRF guard blocks non-public addresses by default, so indexing failed with `URL resolves to a non-public address`.

## Risk
The flag disables the private-address check for **all** outbound calls from the container (web crawl, MCP, agent tools, model drivers), not just the embedding call. Violates the second-brain PRD principle (`docs/PRD.md` §7.4) that the engine must not be trusted to enforce isolation.

## Resolve before
Any multi-user use, shared vaults, or ingesting untrusted URLs (PRD Phase 2).

## Options
- Local proxy/forwarder with a public-resolving hostname to the gateway, keeping the guard on.
- Locally hosted embedding model (changes retrieval results being evaluated).
- Egress firewall rules on the RAGFlow container, allowing only the gateway.
- Check whether newer RAGFlow versions support a per-host allowlist.

## Related quick notes
- `vm.max_map_count` must be re-set after each Rancher VM restart.
- `KVROCKS_PORT=6390` must be set on every `docker compose up` (6379 is used by another container).
