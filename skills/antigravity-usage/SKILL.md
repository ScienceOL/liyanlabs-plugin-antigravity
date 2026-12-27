---
name: antigravity-usage
description: Browse local Antigravity conversations, run and monitor Cascade turns, resolve approvals, and inspect quota and usage.
---

# Use Local Antigravity

Use the current authorized installation on its explicitly selected online
device. Discover the host-prefixed tool names from the active tool list; the
declared names live under `antigravity.*`.

- **Discovery, Account & Models**:
  - `antigravity.overview`: inspect local Hub/LS daemon connectivity (live Connect-RPC vs. offline SQLite/transcript fallback), discovered homes (`~/.gemini/antigravity`, `$ANTIGRAVITY_HOME`, and running WSL homes), projects, and user settings.
  - `antigravity.account.status`: inspect account identity, tier, billing mode, quota buckets, credits, and 14-day local token statistics for a home (`homeId`, `refresh`).
  - `antigravity.models.list`: list available Cascade models, capabilities, default override model, and optional quota fractions for a home.
- **History & Conversation Inspection** (available live and in offline SQLite/transcript fallback):
  - `antigravity.threads.list`: list Antigravity conversations with cursor pagination (`cursor`, `limit`) and filters (`workspace`, `projectId`, `archived`, `pinned`, `search`, `includeSubagents`).
  - `antigravity.thread.read`: read paginated turns (`turnOffset`, `limit`), trajectory steps, model usage, active turn state, and pending interactive approvals for one conversation (`threadId`).
  - `antigravity.turn.poll`: poll incremental streaming updates (`afterCursor`), context window usage, and pending interaction requests for an active or recently completed conversation.
  - `antigravity.task.status`: read a concise execution status summary and pending approval count for one conversation.
- **Conversation Execution & Management** (requires a live local Hub/LS daemon):
  - `antigravity.thread.start`: start a new Cascade conversation and asynchronously dispatch its first prompt (`prompt`, with optional `homeId`, `cwd`, `projectId`, `title`, `model`, `tags`).
  - `antigravity.turn.send`: send a follow-up user prompt (`threadId`, `prompt`, optional `model`) to an existing conversation.
  - `antigravity.turn.cancel`: cancel an active Cascade invocation (`threadId`, optional `killBackgroundTasks`).
  - `antigravity.approval.respond`: respond to a pending command, permission, file permission, MCP, approval, or ask-question prompt (`threadId`, `approvalId`, `decision` in `allow | allow_conversation | allow_workspace | decline | cancel | submit`, plus optional `commandLine` or `answers`).
  - `antigravity.thread.manage`: update conversation metadata (`action` in `rename | archive | unarchive | pin | unpin`, with `title` for rename).
- **Destructive Actions** (require explicit user confirmation):
  - `antigravity.thread.delete`: permanently delete an Antigravity conversation via the local daemon (`threadId`).

Report unavailable devices, offline daemons, read-only fallback limitations,
and failed turns directly without inventing results. Never expose raw local
executable paths, daemon CSRF tokens, or account credentials in summaries.
