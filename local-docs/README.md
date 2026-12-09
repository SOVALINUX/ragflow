# Local deployment of this fork

Notes for the RAGFlow instance that the Second Brain project (`/Users/Siarhei_Nekhviadovich/code/second-brain`) runs against. Upstream documentation is in `docs/`; this folder only covers what is specific to this fork and machine. How the Second Brain *uses* RAGFlow (datasets, API, scripts) is documented there, in `docs/ragflow.md`.

| Doc | Content |
|---|---|
| [dial-setup.md](dial-setup.md) | Runtime prerequisites, start, DIAL embedding model, API key |
| [chat-and-agentic.md](chat-and-agentic.md) | Chat assistant config and naive vs agentic findings (December 2026) |
| [backlog/](backlog/) | Open RAGFlow issues found while using it |

## Code

| What | Where |
|---|---|
| Fork (working copy) | `/Users/Siarhei_Nekhviadovich/code/ragflow`; the deployed branch is `local/dev` |
| Feature worktrees | `/Users/Siarhei_Nekhviadovich/code/ragflow-wt/` |
| Remotes | `origin` = `git@github.com:SOVALINUX/ragflow.git` (fork), `upstream` = `git@github.com:infiniflow/ragflow.git` (never a target) |
| Base version | upstream v1.0.0 plus local commits (compose override, named logs volume, `VERSION_SUFFIX` build arg, fix for gpt-5+/o-series params in OpenAI/Azure drivers) |
| Backend | Go server (`bin/ragflow_server` with `--api`, `--ingestor`, `--syncer`, `--admin`). The running container has no source, only the binary, `conf/` and `agent/templates/` |

Changes to the fork: a worktree from `origin/main`, implement and test there, push, PR to `SOVALINUX/ragflow` `main`. Merging into `local/dev`, rebuilding the image and restarting the stack are done by the owner.

## Running stack

Compose project `docker`, files in `docker/` (`docker-compose.yml` + `docker-compose.override.yml`). Containers: `docker-ragflow-cpu-1`, `docker-es01-1`, `docker-mysql-1`, `docker-minio-1`, `docker-kvrocks-1`, `docker-nats-1`. The image is built locally (`ragflow:local-<date>-<time>`, tag set by `RAGFLOW_IMAGE` in `docker/.env`).

| URL | Purpose |
|---|---|
| http://localhost | Web UI (create/login account) |
| http://localhost:9380 | API (`/api/v1/...`) |
| http://localhost:9381 | Admin |

Local-only tweaks in the override: no kvrocks host port (6379 is used by another project); a named volume for `ragflow_logs` (the `./ragflow-logs` bind mount fails with a chown error on macOS); `ALLOW_ANY_HOST=true` so RAGFlow can call the DIAL gateway on a VPN private IP (disables the SSRF private-address check for all outbound calls; POC only, see [backlog/allow-any-host.md](backlog/allow-any-host.md)).

## Restart and rebuild

Always run from the compose dir, and always pass `KVROCKS_PORT=6390` (host 6379 is taken):

```
cd docker
KVROCKS_PORT=6390 docker compose up -d                 # start / apply config changes
KVROCKS_PORT=6390 docker compose restart ragflow-cpu   # restart only RAGFlow
KVROCKS_PORT=6390 docker compose down                  # stop (data volumes are kept)
docker logs -f docker-ragflow-cpu-1                    # logs
```

After a machine or Rancher Desktop VM restart, Elasticsearch needs this again:
`rdctl shell sudo sysctl -w vm.max_map_count=262144`

Rebuild the image after changing the fork (from the repo root):

```
docker build --build-arg VERSION_SUFFIX=local-$(date +%Y%m%d-%H%M) -t ragflow:local-<same suffix> .
```

then set `RAGFLOW_IMAGE=ragflow:local-<same suffix>` in `docker/.env` and run `KVROCKS_PORT=6390 docker compose up -d`. The suffix shows in `/ragflow/VERSION` inside the container. (The build command is inferred from the Dockerfile `ARG`, not re-run when written.)

## API reference

- HTTP API: `docs/references/http_api_reference.md`; Python SDK: `docs/references/python_api_reference.md`; guides: `docs/guides/`.
- Dataset behaviour in v1.0.0: `GET /api/v1/datasets?name=<n>` returns `parser_config` with the built-in ingestion pipeline (`Parser:*`, `GeneralChunker:*`, `Extractor:*`, `Tokenizer:*`); creating a dataset needs `parse_type`.
- Agent/pipeline templates: `/ragflow/agent/templates/*.json` inside the container (or `agent/templates` here).
