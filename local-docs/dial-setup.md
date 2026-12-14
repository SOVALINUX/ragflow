# Setup: prerequisites, start, DIAL embedding model

History of the first setup (RAGFlow v1.0.0 on macOS + Rancher Desktop, December 2026).

## 1. Runtime prerequisites (macOS + Rancher Desktop)

- Rancher Desktop with the moby engine, Kubernetes off, VM >= 16 GB RAM / 6 CPUs.
- Elasticsearch needs `vm.max_map_count >= 262144` inside the VM. It resets on VM restart:
  `rdctl shell sudo sysctl -w vm.max_map_count=262144`
- Disk: images + data need roughly 15-20 GB. Check `df -h /System/Volumes/Data` first.

## 2. Start RAGFlow

```
cd docker
KVROCKS_PORT=6390 docker compose up -d
```

- `KVROCKS_PORT=6390` is required on every `up` because host port 6379 is used by another container.
- Local edits to the upstream compose: `ragflow_logs` is a named volume, and `docker-compose.override.yml` sets `ALLOW_ANY_HOST=true` (see [backlog/allow-any-host.md](backlog/allow-any-host.md)).
- UI: http://localhost (create the first account). API: http://localhost:9380/api/v1. Admin: :9381.

## 3. Configure the embedding model (the part that took the longest)

DIAL (`https://ai-proxy.lab.epam.com`) uses the **Azure URL scheme**: `POST /openai/deployments/<deployment>/embeddings`. RAGFlow providers behave differently:

| Provider | Embeddings URL | Works with DIAL |
|---|---|---|
| OpenAI / OpenAI-API-Compatible | `<base>/embeddings`, model in body | No (404 "Route is not found"); "List models" works only if base ends in `/openai` |
| **Azure-OpenAI** | `<base>/deployments/<model>/embeddings?api-version=…` | **Yes** |

Steps in the UI (avatar, Model providers):
1. Add an instance under **Azure-OpenAI** (not OpenAI-API-Compatible). Base URL `https://ai-proxy.lab.epam.com/openai`, plain DIAL key. API version defaults to `2024-10-21`; leave it.
2. List models, confirm the embedding deployments appear.
3. **Set default models**: choose the embedding model. A dataset fixes its embedding model at creation, so changing the default later means recreating datasets.

Gotchas:
- Deployment ids differ from display names: use `text-embedding-3-small-1`, `text-embedding-3-large-1`, `text-embedding-ada-002`, not `text-embedding-3-small`. A wrong id gives `Unknown deployment`.
- The private-address SSRF guard blocks the gateway (VPN IP) until `ALLOW_ANY_HOST=true` is set.
- Verify the gateway independently of RAGFlow with `scripts/test_dial_embedding.py` in the second-brain repo (key from its `.env`, never printed):
  `set -a; . ./.env; set +a; python3 -I scripts/test_dial_embedding.py text-embedding-3-small-1`
- Registered models are listed by `GET /api/v1/models`; ids look like `text-embedding-ada-002@DIAL@Azure-OpenAI`. The vision model used for image descriptions is `gemini-3.8-flash@DIAL@Azure-OpenAI`.
- To change the embedding model of a dataset: delete it (`DELETE /api/v1/datasets {"ids":[...]}`) and re-import.

## 4. Create the API key

UI: avatar, API, Create new key. Save it without echoing into chat:
`printf '%s' 'ragflow-...' > .ragflow_api_key && chmod 600 .ragflow_api_key` (in the repo that uses it).

## Open items

- Datasets use `text-embedding-ada-002`; consider `text-embedding-3-small-1` / `-large-1` for a quality comparison.
- Content sent for indexing is client data and goes to the DIAL gateway for embedding.
