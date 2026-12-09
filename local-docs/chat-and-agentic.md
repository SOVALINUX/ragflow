# Chat assistant configuration, naive vs agentic mode

Findings from December 2026. The Second Brain does not use RAGFlow chat or agentic mode (quality is poor, see [backlog/agentic-tool-calling.md](backlog/agentic-tool-calling.md)); it answers from `POST /api/v1/retrieval`. Kept for when chat is retried.

## Chat assistant config (`test1`, 2026-12-05)

- Symptom: chat answered "I don't have access to your records". Cause: the default prompt said nothing about the corpus, and one query got no usable retrieval (retrieval and completion both worked again minutes later via `/api/v1/retrieval` and `/api/v1/chat/completions`). The dataset link was never broken.
- Fix via `PUT /api/v1/chats/{id}`: system prompt now describes the corpus (dated transcripts, `Me`/`Them` speakers, `kb__*` reference docs), forbids "no access" replies, and sets an explicit empty-retrieval message; `keyword=true`, `refine_multiturn=true`, `top_n=8` (12 overflows the 8192-token model context), `similarity_threshold=0.1`. Note the prompt fields go under `prompt_config` (a `prompt` key is silently ignored).
- Debug recipe: `POST /api/v1/retrieval` (dataset_ids + question) to test retrieval alone; `POST /api/v1/chat/completions {"chat_id", "question", "stream": false}` for the full chat.

## Naive vs agentic mode (2026-12-06)

- UI "Thinking level" sends `reasoning: 5` (agentic) or `0` (naive) with each message; `POST /api/v1/chat/completions` accepts the same field. Naive prefetches chunks into `{knowledge}` and uses the chat's `prompt_config.system`. Agentic ignores that prompt, uses `prompt_config.agentic_rag.content` (default: `conf/agentic_rag.yaml` in the container) and expects the model to call tools (`grep_chunks`, `search_bm25_chunks`, `search_semantic_chunks`, `list_chunks`).
- Result on DIAL via Azure-OpenAI: `gpt-6.1-sol` never calls a tool and answers from world knowledge (hallucinated public ADNOC projects). `claude-sonnet-5-5@default` plans the right call (`grep_chunks` with `ADNO-[A-Z]+`) but emits it as XML text, so RAGFlow never executes it. Native tool calling does not work through this provider path.
- Test chat `test-agentic` (Sonnet 5.5, corpus-aware `agentic_rag.content`) exists for retrying. Use naive mode (`reasoning: 0`) until tool calling works.
