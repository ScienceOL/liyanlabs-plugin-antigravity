# LiyanLabs Official Antigravity Plugin (`com.liyanlabs.antigravity`)

Standalone official native plugin repository for integrating a user's local
Antigravity Hub/Language Server (LS) daemon, Cascade conversation history,
interactive approvals, project switching, and quota & usage telemetry into
LiyanLabs Web, Desktop, and Mobile.

## Architecture

- **Local-first execution**: The pure-Go `plugin-provider/1` binary runs solely
  on the explicitly selected online Desktop/Runner. There is no server-side
  execution, hosted provider relay, or cloud credential fallback.
- **Live Hub/LS Connect-RPC**: Discovers `$ANTIGRAVITY_HOME`,
  `~/.gemini/antigravity`, daemon discovery descriptors
  (`daemon/hub_*.json` and `daemon/ls_*.json`), and running WSL distro homes,
  then communicates with the local Hub/LS over loopback Connect-RPC for live
  turn streaming, execution, interactive approvals, and thread mutations.
- **Offline SQLite & transcript fallback**: When the local Hub/LS daemon is not
  running, read tools transparently fall back to the local SQLite summary store
  and on-disk transcript files so conversation history and 14-day local token
  statistics remain browsable while clearly reporting read-only availability.

## Repository Layout

- `plugin.json`, `tools.json` — plugin manifest (`connectionModes: ["none"]`,
  `lifecycle: persistent`, `hasSettingsPage: true`) and 13-tool catalog.
- `cmd/liyanlabs-plugin-antigravity/`, `internal/` — pure-Go `plugin-provider/1`
  stdio provider binary.
- `client/shared/` — standalone host types, strict tool decoders, incremental
  turn reducer, demand-owned resource streams, and workspace hooks.
- `client/web/` — Web/Desktop Antigravity Workbench (`client/dist/web.js`).
- `client/native/` — React Native mobile workbench (`client/dist/native.js`).
- `client/build.mjs` & `tools/verify-bundle.mjs` — deterministic esbuild
  (`0.27.7`) bundler and Node VM bundle verifier.
- `build.mjs` — cross-platform Go + client build, staging, and optional
  `liyan plugin validate/pack`.
- `scripts/package.py` & `scripts/test_package.py` — deterministic release
  packager, verifier, Ed25519 signer, and catalog admission publisher.
- `skills/` — `antigravity-setup` and `antigravity-usage` agent skills.

## Tool Catalog

| Tool | Access | Description |
| --- | --- | --- |
| `antigravity.overview` | Read-only | Inspect local Hub/LS daemon connectivity, discovered homes, WSL homes, projects, and user settings. |
| `antigravity.account.status` | Read-only | Read account identity, tier, billing mode, quota buckets, credits, and 14-day local token statistics. |
| `antigravity.threads.list` | Read-only | List conversations from live daemon and local SQLite store with cursor pagination and filters. |
| `antigravity.thread.read` | Read-only | Read turns, trajectory steps, model usage, active turn state, and pending approvals. |
| `antigravity.turn.poll` | Read-only | Poll incremental streaming updates, context window usage, and pending interaction requests. |
| `antigravity.models.list` | Read-only | List available Cascade models, capabilities, default override model, and optional quota fractions. |
| `antigravity.task.status` | Read-only | Read concise execution status summary and pending approval count for a conversation. |
| `antigravity.thread.start` | Mutating | Start a new Cascade conversation and asynchronously dispatch its first prompt. |
| `antigravity.turn.send` | Mutating | Send a follow-up user prompt to an existing conversation. |
| `antigravity.turn.cancel` | Mutating | Cancel an active Cascade invocation (optionally terminating background tasks). |
| `antigravity.approval.respond` | Mutating | Resolve pending command, permission, file permission, MCP, approval, or ask-question prompts. |
| `antigravity.thread.manage` | Mutating | Rename, archive, unarchive, pin, or unpin a conversation. |
| `antigravity.thread.delete` | Destructive | Permanently delete a conversation via the local daemon. |

## Security Posture

- **Strict bootstrap**: Both the provider and Web/Native client modules enforce
  `connectionModes: ["none"]` and reject unexpected or non-empty configuration
  payloads during initialization.
- **Loopback-only RPC**: Live daemon communication strictly validates loopback
  targets (`127.0.0.1`, `localhost`, `::1`) discovered from local daemon
  descriptors on the selected device; remote RPC endpoints are rejected.
- **Zero secret or path leakage**: Daemon CSRF tokens, authentication material,
  and raw local executable paths stay strictly inside the local Go provider
  process and are never serialized into tool responses, client DTOs, or server
  state.
- **Explicit destructive boundaries**: `antigravity.thread.delete` is marked
  `destructive: true` in `tools.json` and requires explicit user confirmation.

## Prerequisites

- Go 1.25+
- Node.js 22+ and npm
- Python 3.12+ (for packaging scripts and unit tests)
- Optional for local archive packing/import: `liyan` CLI on `PATH`

## Local Development & Verification

```bash
npm install
npm run typecheck
npm test
npm run build:client
npm run verify:bundle
go test -race -count=1 ./...
python -m unittest discover -s scripts -p "test_*.py" -v
```

## Building & Packaging

Build and stage for the current host platform:

```bash
node build.mjs
```

Cross-compile and stage all four Desktop targets (`windows-x64`, `linux-x64`,
`darwin-x64`, `darwin-arm64`):

```bash
node build.mjs --all
```

Pass `--skip-pack` to build provider binaries, client bundles, and staged
directories without invoking `liyan plugin validate/pack`.

## License

Licensed under the [MIT License](LICENSE). Icon provenance and licensing
details are recorded in `assets/SOURCE.md`.
