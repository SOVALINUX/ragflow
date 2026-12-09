# RAGFlow agentic retrieval: Azure/DIAL tool forwarding

**Observed:** December 8, 2026. **Priority:** blocks agentic retrieval in the POC.

## Reproduction and evidence

In the second-brain repo run `.venv/bin/python -u .claude/skills/crawl-meetily/scripts/eval_meetily.py --vault adnoc`.
The same `test1` assistant answers 11/12 transcript-grounded cases in naive mode
(`reasoning: 0`), but 0/12 in agentic mode (`reasoning: 5`). All agentic
responses have empty `reference.chunks`; many ask for a transcript that is
already indexed.

The existing `test-agentic` assistant has an explicit evidence-first,
corpus-aware agentic prompt. Its tested responses emit `<invoke ...>` XML as
answer text rather than executing searches; other requests time out after
120 seconds. Its completed run passed 0/12: nine XML-only responses with no
retrieved references and three timeouts. See `data/adnoc/meetily/eval/meetily_agentic_configured_results.json`
in the second-brain repo for the complete run, including per-case outcomes and timeouts.

## Likely root cause from read-only source inspection

In the local fork:

- `internal/entity/models/chat_tools.go`, `runToolLoop`, sets `cfg.Tools`
  and `cfg.ToolChoice = "auto"` before calling `ChatWithMessages`.
- `internal/entity/models/azure_openai.go`, `ChatWithMessages`, constructs
  its own request body and forwards messages, stream, temperature, top_p,
  max_tokens, and stop, but **does not forward Tools or ToolChoice**.
- The streaming Azure method also constructs its own request body and omits
  those tool fields.

This omission is consistent with the observed behavior: a prompt names
tools, but the provider receives no native tool definitions, so the model
either refuses or produces textual tool calls. This is a source-level
diagnosis, not a captured request from the running container; confirm the
deployed build and wire payload before declaring the runtime cause proven.

## Fix acceptance criteria

1. Forward native tool definitions and tool choice in the Azure provider's
   appropriate streaming and non-streaming request paths.
2. Preserve tool call messages and parse tool-call responses across rounds.
3. Add provider tests asserting outgoing `tools`/`tool_choice`, plus a mocked
   two-round test that executes a tool and then answers with its evidence.
4. Repeat these meeting evals; positive answers must include retrieved source
   references, not just the correct names.
5. Add cancellation/deadline coverage for runaway generations.

Per the second-brain `AGENTS.md`, fork changes require a **new agent**, a new worktree and branch
from `SOVALINUX/ragflow` main, and a PR to that fork's main. Do not change the
existing `local/dev` working copy. Merge/rebuild/restart remain with the user.
No fork files or running assistant settings were changed in this evaluation.
