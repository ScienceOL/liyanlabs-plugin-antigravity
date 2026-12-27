---
name: antigravity-setup
description: Configure and verify the local Antigravity plugin on the explicitly selected online device.
---

# Configure Local Antigravity

Use the installation and device in the current setup context. The selected
online Desktop or Runner communicates directly with the local Antigravity
Hub/Language Server (LS) daemon over loopback Connect-RPC and reads local
Antigravity state on that device.

1. Call `plugin_setup` with `action: "status"`, this installation ID, and the
   user's `language` (`zh`, `en`, or `ja`). If the plugin is disabled or the
   selected device is offline, explain how to bring that exact device back
   online. Do not switch devices or fall back to server execution.
2. If status returns `questions`, pass the exact array unchanged to
   `ask_user_question` as the only tool call, then apply the answers with
   `action: "configure"` and the current revision.
3. Antigravity uses `connectionModes: ["none"]` and requires no separate
   provider connection. Once enabled with permissions approved on the selected
   online device, it automatically discovers:
   - `$ANTIGRAVITY_HOME` (when configured) and `~/.gemini/antigravity`
   - Live daemon discovery descriptors under `daemon/hub_*.json` and
     `daemon/ls_*.json` for loopback Connect-RPC connectivity
   - Running WSL distro homes accessible from the selected Windows device
   - Offline local SQLite summary stores and transcript files as a read-only
     fallback when the live Hub/LS daemon is not running
4. Verify readiness with `antigravity.overview` and
   `antigravity.account.status`.
   - If `antigravity.overview` reports offline read-only fallback mode (no live
     Hub/LS daemon detected), inform the user that conversation history and
     local token statistics remain readable from SQLite/transcripts, while
     starting turns, streaming updates, answering approvals, and managing
     threads require launching Antigravity on that same device.
   - If the selected home is signed out, guide the user to sign in inside the
     local Antigravity app on that exact device.

Daemon CSRF tokens, local credentials, and raw executable paths stay strictly
inside the local provider on the selected device and never enter chat, client
DTOs, or server state. Use the separate `antigravity-usage` skill for browsing
conversations, dispatching Cascade turns, resolving approvals, and inspecting
quota and usage.
