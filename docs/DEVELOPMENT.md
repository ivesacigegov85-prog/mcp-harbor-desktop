# Developer guide

## Source build

Use Go 1.27.x, Node 24 with npm and pnpm 11.25.0. The verified toolchain is Go 1.27.5 and Node 24.22.3. The desktop binary uses Wails v3, the official Go MCP SDK, gopsutil, a pure Go SQLite driver and the OS credential store. Product users do not need the development toolchain.

1. On Windows x64 or ARM64 ensure the [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/) is installed. MSVC is not required for this build. The Go race detector requires a supported C compiler.
2. On macOS use Xcode Command Line Tools and an unlocked Keychain. On Ubuntu 24.04 use `build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`, a desktop session and an unlocked Secret Service provider. Some desktops require a StatusNotifier host to display the tray. See [Wails documentation](https://wails.io/).
3. Clone the repository. From its root run the following. Use `pnpm build` before the first Go build because `dist` is embedded.

```sh
pnpm install --frozen-lockfile
go mod download
go mod verify
pnpm build
go run .
```

Running the desktop app opens your real OS profile. Prefer `pnpm run test:ui` for development that involves client writes. For a manually operated disposable session use `pnpm build`, `pnpm exec vite build --mode harness`, then `go run -tags harness .` and open the loopback URL printed by the process. Close the host when finished. The production UI compiles out the test RPC branch. Packaging verifies that the bridge markers are absent. Only the isolated renderer in `build/renderer-test` is embedded by `-tags harness`. The harness uses a temporary directory and volatile key, excludes production bindings and is never a release artifact. `pnpm dev` starts a UI asset server only. It does not implement the native bridge.

## Architecture and ownership

| Layer | Responsibility |
| --- | --- |
| `main.go` | Wails window, menu, tray, file dialog, HTTPS browser handoff, CLI modes and shutdown |
| `src/App.tsx`, `src/workspace.ts` | Profile and navigation state, controlled confirmation, visible-window polling and bilingual messages |
| `src/api.ts`, `internal/harbor/api.go` | Typed renderer contract, backend action allowlist and public error codes |
| `hub.go`, `mcp.go` | Session ownership, per-server exclusion, health probes, MCP capabilities, schema validation and approved calls |
| `builtin.go`, `commands.go`, `child_*.go` | Offline MCP utilities, executable resolution, filtered child environment and process flags |
| `storage.go`, `profiles.go`, `migration.go` | Encrypted records, isolated profiles, secret-free migration and local review |
| `clients.go`, `detach.go` | Seven fixed file destinations, protocol conversion, minimal edits, encrypted preimages, drift checks, selective removal and exact restoration |
| `assistant.go`, `assistant_provider.go`, `src/Assistant.tsx` | Offline intent matching, opt-in structured model suggestions, local target resolution, review and explicit routing. Model text cannot select an RPC or command. |
| `privacy.go`, `src/Store.tsx` | Prevent literal protected values in service metadata, scrub results and directory fields, and compare already loaded listings. |
| `saved.go`, `src/Discover.tsx`, `src/Downloads.tsx` | Profile bookmarks, on-demand queries, installer approvals, cancel and update controls |
| `registry.go`, `install.go`, `package.go` | Public metadata, local cache, single-use confirmation tokens and isolated version directories |
| `scripts/`, `packaging/` | App assets, dependency notices, smoke tests, checksums and OS packages |

A Hub owns exactly one active profile. Config mutations clone, validate, write the encrypted catalog and then swap the in-memory pointer. A live connection has its own lifetime. Only one foreground call or lifecycle action can reserve a given server at a time. A background check cannot replace a newer manual result. The Doctor limits simultaneous tests to three and uses a 90-second batch budget. An imported entry requires review. A passing handshake and capability enumeration are required for a rollback checkpoint.

The UI samples directly owned processes every two seconds while visible. Missing readings remain unavailable. Latency measures capability listing and the applicable discovery or ping during a recheck. Doctor timing includes setup. Keep the distinction when adding metrics.

For the [current protocol](https://modelcontextprotocol.io/specification/2026-07-28/changelog), use SDK negotiation and discovery. For legacy services use session initialization and ping. Do not send a tool call as a connectivity test. Redirects are disabled on public metadata and authenticated MCP requests. Reject cross-origin authenticated traffic even for legacy SSE subrequests.

## Navigation, cache and approvals

- `internal/harbor/catalog.go` stores encrypted pages under a profile-specific key. A successful read of public metadata replaces the previous page position. The limits are 25 pages per profile, 64 overall and 1,000 deduplicated cards per view. Local filtering runs in `src/Offline.tsx`. Clearing increments an epoch so late requests cannot repopulate the cache. Search terms and catalog pages do not travel in migrations.
- `toolIndex` copies up to 4,096 tool names from the active sessions. It performs no discovery calls. Tool selection uses both the server ID and tool name. Playground still requires confirmation before dispatch.
- `reviewRevision` tracks server set changes separately from general database updates. Theme changes do not invalidate a diagnosis. A snapshot preview must still match the reviewed server set and active profile. Doctor receives a list of servers explicitly approved for a new launch.
- `src/Batch.tsx` processes reviewed operations in order. Cancellation skips work that has not started. Retrying rebuilds the selection from current server IDs and goes through review again.
- `harness.go` uses one test worker with a fresh temporary catalog for each browser context. A reload keeps the same profile. HTTP readiness checks do not reset a running test. Use a Chromium browser that sends Fetch Metadata for document navigation.

## Local data and development

`os.UserConfigDir()/MCP Harbor Desktop` is the data root. It contains `harbor.db`, managed `packages/<id>/<slot>` and `work/<id>`. The package directory is managed. The work directory can contain user-created files and is left intact on service removal. Do not copy this directory between accounts as a migration mechanism. The vault master key has the product name and a path-scoped key identifier in the OS vault.

The migration schema identifier is `mcp-harbor/1`. It deliberately omits secret values, original internal IDs, package locations, launch approvals, events, backups and snapshots. The optional `saved` array contains only source IDs and listing names. No directory request is made during preview. The [portable test profile](../internal/harbor/testdata/portable-profile.json) is an actual Windows export with the built-in Toolbox. Every native target imports and calls that server. Preserve backward reading when introducing a new format.

## Install lifecycle

`Prepare` fetches package metadata and creates a short-lived plan tied to the active profile and catalog revision. npm checks the Node build’s actual [CPU architecture](https://docs.npmjs.com/cli/v11/configuring-npm/package-json/#cpu), OS, Node engine and npm range. Never turn arguments into shell text. A new slot must be a real directory beneath the catalog. `Install` consumes the token once. It reserves the server, registers a cancel function and commits only after the entry point resolves. On cancellation or failure, only the new slot is eligible for cleanup. Closing Harbor cancels and waits for those jobs.

Update checks run at most four requests at a time. A stale response cannot update a different profile or modified server. The latest check records a time and an error or newer version. Docker tags and versions that cannot be ordered safely require manual review. Re-run discovery after an upgrade to establish a healthy checkpoint.

## Checks and releases

See [testing](TESTING.md), [client adapters](ADAPTERS.md), [extensions](EXTENSIONS.md) and [release engineering](RELEASE.md). Use the lockfiles and pinned CI tools. Commit generated application icons and real demo captures after reviewing them. Keep installers and test evidence containing local paths out of the source branch.
