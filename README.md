<p align="center"><img alt="MCP Harbor Desktop sail logo" src="assets/harbor.svg" width="80"></p>

<h1 align="center">MCP Harbor Desktop</h1>

<p align="center"><strong>One place to manage your MCP servers.</strong></p>

<p align="center">
  <a href="README.zh-CN.md">简体中文</a> ·
  <a href="docs/INSTALL.md">Download and install</a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="docs/TESTING.md">Verification</a> ·
  <a href="CONTRIBUTING.md">Contribute</a>
</p>

Build a personal library of AI tools. Browse the official MCP Registry, save a server to a wishlist, install a version you choose, connect it to several clients and take your profile to another computer. Harbor runs locally, requires no Harbor account and is free under the [MIT license](LICENSE).

**1.2.0 · [Download for Windows, macOS or Linux](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/releases/tag/v1.2.0)** · [Installation and SHA-256](docs/INSTALL.md) · [What we verified](docs/TESTING.md)

The [download mirror](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/tree/v1.2-builds) also includes a source archive and SHA-256 checksums. Windows builds are unsigned. macOS apps are ad hoc signed and unnotarized. This independent project has no affiliation with the similarly named [MCP Harbor directory](https://mcpharbor.app/).

![The running desktop interface with three bundled servers, two live processes and recent activity](docs/media/overview.png)

The screenshot uses an isolated profile with the three bundled servers. The readings and events come from the running application. A fresh profile starts with only Harbor Toolbox, stopped.

## Find a tool without remembering its server

Start **Harbor Toolbox**, press **Ctrl K** or **⌘ K**, type `text stats` and press Enter. Harbor opens the tool in Playground with its parameter schema. You can inspect the request before sending it. Quick search reads names from connected servers without starting any others.

![Search for a live tool by name and inspect it in Playground](docs/media/tool-search.png)

**New in [1.2.0](docs/RELEASE-1.2.0.md)**

- **Discover → Offline catalog** lets you filter recent Registry results by name, description, format or version without a connection. Use **Verify online** before setup. Cached pages belong to the current profile.
- **My Servers** can hand a selection to MCP Doctor or Clients. During a batch, skip queued items or retry just the failures. Opening a recovery preview binds it to the server configuration you saw.
- **Ask Harbor** recognizes requests like “Show cached tools” and “Sync Harbor Toolbox to VS Code”. It asks you to separate conflicting operations and checks for protected values before sending a search or a model request.

<details>
<summary>Offline browsing and a batch with one missing runtime</summary>

![Local filtering on previously downloaded public Registry metadata](docs/media/offline-catalog.png)

The last row below is a deliberately missing executable in an isolated profile. Two bundled servers started successfully.

![Real partial startup result with a retry for the failed row only](docs/media/batch-report.png)

</details>

## Ask Harbor

Press **Ctrl I** or **⌘ I**. Try “Count words: Hello Harbor” to run a real local tool, or “Find a tool to read PDFs” to preview a Registry search. Check the proposed target before proceeding. Start with offline commands, or opt in to Ollama or OpenAI for a single message. Read the [assistant guide](docs/ASSISTANT.md) and [security review](docs/SECURITY-REVIEW.md) first. Live model inference is unverified.

![English assistant in a 760-pixel dark window](docs/media/assistant-dark.png)

## Install

| System | Package | Requirements |
| --- | --- | --- |
| Windows x64 and ARM64 | [Per-user setup or portable ZIP](docs/INSTALL.md#windows) | Microsoft WebView2 |
| macOS Apple silicon and Intel | [DMG](docs/INSTALL.md#macos) | Tested on macOS 15. Check local signing policy |
| Linux x64 and ARM64 | [Debian package or tarball](docs/INSTALL.md#linux) | GTK 4, WebKitGTK 6, an unlocked Secret Service |

For the bundled tools there is no need to install Go, Node.js or Python. See [build from source](docs/DEVELOPMENT.md) and [tested OS versions](docs/TESTING.md).

Third-party servers can require their own runtimes, accounts, permissions and paid APIs. No third-party server is installed automatically on first launch.

## Quick start

1. In **Overview**, click the play button next to **Harbor Toolbox**. Switch language from the top bar if needed.
2. Open **Playground**, select **text_stats**, enter `{"text":"Hello Harbor"}` and choose **Call tool**. Check the target and parameters before approving. The response includes byte and character counts.
3. Open **Diagnostics** and run **MCP Doctor**. Inspect the protocol, tool count, local runtimes and client file status. A stopped server can be checked temporarily. The Doctor never calls its tools.
4. In **Clients**, choose servers and target files. Close the target apps, review the additions, then choose **Back up & apply**. Reload the clients. Open **Backups** to restore an unchanged file. If the client has rewritten it, review selective removal.
5. To connect a real remote server, open **Discover** and review the [OpenAI Docs](https://developers.openai.com/learn/docs-mcp) template. To install a local package, search the official directory, choose a source and check the version, commands and destination before approving.

<details open>
<summary><strong>Recorded walkthrough</strong> · start → discover → inspect → approve → diagnose</summary>

![Actual application frames showing the Toolbox, a confirmed text tool call, diagnosis and a language and theme switch](docs/media/walkthrough.gif)

The sequence uses real UI captures and an isolated backend. It skips waiting between actions. Recreate it with `pnpm demo`.

</details>

<details>
<summary>Discovery, compact layout, dark mode and MCP Doctor</summary>

![Compare Registry versions and runtime requirements](docs/media/compare.png)

![Browse servers, save a listing or use the offline collection](docs/media/discover.png)
![Dark mode at 760 pixels](docs/media/discover-compact.png)

![Dark overview](docs/media/dark.png)
![Doctor results in Chinese](docs/media/doctor.png)

</details>

## What it does

| Workflow | Behavior |
| --- | --- |
| Assistant | Use bilingual commands, review local tool calls, preselect clients or start migration. Optional model replies can only suggest supported actions. |
| Store | Browse by task, filter loaded results by runtime and library status, save searches and compare up to three real listings. |
| My Servers | Add commands or URLs, group, tag, favorite and batch-control servers. View current health, uptime, errors, latency and available direct-process CPU and memory. |
| Discover | Search the [official Registry](https://modelcontextprotocol.io/registry/about), filter by category, inspect repository, source, package and platform metadata. Popular ranks a disclosed sample by observed GitHub stars. Missing data stays unknown. |
| Install and update | Preview version-pinned npm or PyPI installs, or a tagged Docker pull. Check prerequisites, inspect the exact argument list and approve. User commands can also invoke npx, Python, uv and uvx. |
| Downloads and updates | Press Ctrl J to see this session’s installs, cancel a running job, review an upgrade or reinstall a migrated package. A wishlist belongs to the selected profile. |
| MCP Doctor | Check the runtime, variables, transport, negotiated protocol and capabilities. See bilingual fixes and export a redacted report. |
| Universal MCP Profile | Select multiple servers and clients. Preview additive changes, keep encrypted backups and reject conflicts or a file changed after preview. |
| MCP Migration | Export the library and wishlist without protected values. Import into a new profile, review paths and missing runtimes, reinstall managed packages and rebind credentials. |
| Rollback | Restore a previously verified launch configuration, compare named snapshots, or undo a client file change. These are separate operations. |
| Playground and Logs | Inspect tools, resources, prompts and schemas. Validate JSON and confirm each request. Search events without retaining raw tool input or response bodies. |

### How the workflows compare

| Job | [Official Registry](https://modelcontextprotocol.io/registry/about) | [MCP Inspector](https://github.com/modelcontextprotocol/inspector) | Harbor Desktop |
| --- | --- | --- | --- |
| Find a published server | Directory API | Connect to a selected server | Search with package and runtime review |
| Inspect a protocol session | Metadata only | Dedicated interactive testing | Live tools, resources, prompts and health checks |
| Manage several client files | Consumer responsibility | Outside the inspector workflow | One preview, verified backups and recovery |
| Move to another machine | Metadata source | Reconnect manually | Reviewable profile export and reinstallation checklist |

The [research report in Chinese](docs/RESEARCH.zh-CN.md) compares 14 projects and client workflows, with upstream documentation and user issue references.

## Client compatibility

| Client target | Format | stdio | HTTP | Legacy SSE | Observed with a real client, signed out |
| --- | --- | :---: | :---: | :---: | --- |
| OpenAI Codex | TOML | ✓ | ✓ | — | CLI discovered tools and resources |
| Claude Desktop | JSON | ✓ | — | — | Windows app retained the entry. **Handshake pending** |
| Claude Code | JSON | ✓ | ✓ | ✓ | CLI discovered tools on all three transports |
| Cursor | JSON | ✓ | ✓ | ✓ | Cursor Agent found tools, resources and prompts |
| VS Code · Copilot | JSON | ✓ | ✓ | ✓ | Copilot CLI listed and read user entries |
| VS Code · Local | JSONC | ✓ | ✓ | Fallback | Editor CLI rewrote the file and preserved entries |
| Gemini CLI | JSON | ✓ | ✓ | ✓ | Initialization and ping on all three transports |

Columns indicate configuration support. HTTP means Streamable HTTP. VS Code Local uses HTTP negotiation for legacy URLs. Select the appropriate VS Code target. Protected remote headers stay in Harbor. See [client paths and restrictions](docs/ADAPTERS.md) and [exact versions and checks](docs/TESTING.md). The tests do not cover authenticated AI conversations.

## Local operation and safety

The app uses Go, Wails 3, the [official MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk), React, TypeScript, Tailwind and SQLite. It negotiates [MCP 2026-07-28](https://modelcontextprotocol.io/docs/2026-07-28/learn/versioning) and supports older sessions where required. Desktop data is protected with a key in the native credential store. The production app has no management web server.

Use protected fields for sensitive values. A third-party command has your account’s permissions. Keep secrets out of labels, paths, URLs, arguments and screenshots. An active remote connection makes periodic capability checks. Review [SECURITY.md](SECURITY.md) for data retained on disk, network behavior and reporting.

## FAQ

**Why is an optional runtime missing?** Only install runtimes required by the server you chose. The bundled utilities work offline.

**Why is sync blocked?** Harbor refuses conflicting keys, malformed files, unsupported transports, protected remote headers, pending migration review and changed files. Resolve the cause or choose a new server ID, then preview again.

**Will Stop also stop a client’s copy?** Harbor stops the session it owns. A third-party client can start another process. Disconnecting a remote service closes your connection and leaves its host running.

**How do I recover from an update?** A failed managed install keeps the previous catalog entry. If the new version starts incorrectly, use the server menu’s rollback option after a successful earlier check. Restore a client file separately. A snapshot does not contain package binaries.

**Which shortcuts work?** Ctrl I opens the assistant, Ctrl J opens downloads, Ctrl K searches, Ctrl N adds a server, Ctrl 1–8 navigates, Ctrl comma opens settings and Esc closes dialogs. Use Command on macOS.

## Project

[Contributing](CONTRIBUTING.md) · [Code of conduct](CODE_OF_CONDUCT.md) · [Security](SECURITY.md) · [Architecture](docs/DEVELOPMENT.md) · [Adapters](docs/ADAPTERS.md) · [Extensions](docs/EXTENSIONS.md) · [Brand](docs/BRAND.md) · [Roadmap](ROADMAP.md) · [Changelog](CHANGELOG.md) · [Release checklist](docs/RELEASE.md)

Contribute a reproducible bug report, fixture, client adapter, translation, template or registry connector. Include the operating system and client version that you actually tested.
