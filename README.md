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

A local desktop application to find, install, run, diagnose and share Model Context Protocol servers across AI clients. Core features are free under the [MIT license](LICENSE). No Harbor account or hosted backend is required.

**0.3.0 preview.** Windows 10 x64 has been exercised on a desktop. See the [platform matrix](docs/TESTING.md) before using any other package. This independent project has no affiliation with the similarly named [MCP Harbor directory](https://mcpharbor.app/).

![The running desktop interface with three bundled servers, two live processes and recent activity](docs/media/overview.png)

The screenshot uses an isolated profile with the three bundled servers. The readings and events come from the running application. A fresh profile starts with only Harbor Toolbox, stopped.

## Install

- **Windows x64** — [installer, portable archive and checksums](docs/INSTALL.md). The main program uses Microsoft WebView2. No Go, Node or Python installation is needed to run Harbor and its bundled tools.
- **macOS and Linux** — [experimental packages and native build requirements](docs/INSTALL.md). Target-device validation is pending. Unsigned previews can be blocked by platform policy.
- **From source** — follow the [developer guide](docs/DEVELOPMENT.md). [Desktop CI](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/workflows/desktop.yml) builds artifacts when run. No public release is implied.

Third-party servers can require their own runtimes, accounts, permissions and paid APIs. No third-party server is installed automatically on first launch.

## Quick start

1. In **Overview**, click the play button next to **Harbor Toolbox**. Switch language from the top bar if needed.
2. Open **Playground**, select **text_stats**, enter `{"text":"Hello Harbor"}` and choose **Call tool**. Check the target and parameters before approving. The response includes byte and character counts.
3. Open **Diagnostics** and run **MCP Doctor**. Inspect the protocol, tool count, local runtimes and client file status. A stopped server can be checked temporarily. The Doctor never calls its tools.
4. In **Clients**, choose servers and target files. Close the target apps, review the additions, then choose **Back up & apply**. Reload the clients. Use **Backups & restore** to undo an unchanged file.
5. To connect a real remote server, open **Discover** and review the [OpenAI Docs](https://developers.openai.com/learn/docs-mcp) template. To install a local package, search the official directory, choose a source and check the version, commands and destination before approving.

<details open>
<summary><strong>Recorded walkthrough</strong> · start → inspect → approve → diagnose</summary>

![Actual application frames showing the Toolbox, a confirmed text tool call, diagnosis and a language and theme switch](docs/media/walkthrough.gif)

The sequence uses real UI captures and an isolated backend. It skips waiting between actions. Recreate it with `pnpm demo`.

</details>

<details>
<summary>Dark mode and MCP Doctor</summary>

![Dark overview](docs/media/dark.png)
![Doctor results in Chinese](docs/media/doctor.png)

</details>

## What it does

| Workflow | Behavior |
| --- | --- |
| My Servers | Add commands or URLs, group, tag, favorite and batch-control servers. View current health, uptime, errors, latency and available direct-process CPU and memory. |
| Discover | Search the [official Registry](https://modelcontextprotocol.io/registry/about), filter by category, inspect repository, source, package and platform metadata. Popular ranks a disclosed sample by observed GitHub stars. Missing data stays unknown. |
| Install and update | Preview version-pinned npm or PyPI installs, or a tagged Docker pull. Check prerequisites, inspect the exact argument list and approve. User commands can also invoke npx, Python, uv and uvx. |
| MCP Doctor | Check the runtime, variables, transport, negotiated protocol and capabilities. See bilingual fixes and export a redacted report. |
| Universal MCP Profile | Select multiple servers and clients. Preview additive changes, keep encrypted backups and reject conflicts or a file changed after preview. |
| MCP Migration | Export without protected values. Import into a new profile, review paths and missing runtimes, reinstall managed packages and rebind credentials. |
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

| Client target | File format | stdio | Streamable HTTP | Older SSE |
| --- | --- | :---: | :---: | :---: |
| OpenAI Codex | TOML | ✓ | ✓ | — |
| Claude Desktop | JSON | ✓ | — | — |
| Claude Code | JSON | ✓ | ✓ | ✓ |
| Cursor | JSON | ✓ | ✓ | ✓ |
| VS Code · Copilot | JSON | ✓ | ✓ | ✓ |
| VS Code · Local | JSONC | ✓ | ✓ | ✓ |
| Gemini CLI | JSON | ✓ | ✓ | ✓ |

A check means Harbor can generate that file entry. All seven targets have isolated file round-trip tests. Codex CLI additionally parsed generated local and remote entries on the test machine. The other clients have not been exercised end to end. Select the correct VS Code harness. Remote entries with protected headers stay in Harbor. See [exact paths and restrictions](docs/ADAPTERS.md).

## Local operation and safety

The app uses Go, Wails 3, the [official MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk), React, TypeScript, Tailwind and SQLite. It negotiates [MCP 2026-07-28](https://modelcontextprotocol.io/docs/2026-07-28/learn/versioning) and supports older sessions where required. Desktop data is protected with a key in the native credential store. The production app has no management web server.

Use protected fields for sensitive values. A third-party command has your account’s permissions. Keep secrets out of labels, paths, URLs, arguments and screenshots. An active remote connection makes periodic capability checks. Review [SECURITY.md](SECURITY.md) for data retained on disk, network behavior and reporting.

## FAQ

**Why is an optional runtime missing?** Only install runtimes required by the server you chose. The bundled utilities work offline.

**Why is sync blocked?** Harbor refuses conflicting keys, malformed files, unsupported transports, protected remote headers, pending migration review and changed files. Resolve the cause or choose a new server ID, then preview again.

**Will Stop also stop a client’s copy?** Harbor stops the session it owns. A third-party client can start another process. Disconnecting a remote service closes your connection and leaves its host running.

**How do I recover from an update?** A failed managed install keeps the previous catalog entry. If the new version starts incorrectly, use the server menu’s rollback option after a successful earlier check. Restore a client file separately. A snapshot does not contain package binaries.

**Which shortcuts work?** Ctrl K searches, Ctrl N adds a server, Ctrl 1–8 navigates, Ctrl comma opens settings and Esc closes dialogs. Use Command on macOS.

## Project

[Contributing](CONTRIBUTING.md) · [Code of conduct](CODE_OF_CONDUCT.md) · [Security](SECURITY.md) · [Architecture](docs/DEVELOPMENT.md) · [Adapters](docs/ADAPTERS.md) · [Extensions](docs/EXTENSIONS.md) · [Brand](docs/BRAND.md) · [Roadmap](ROADMAP.md) · [Changelog](CHANGELOG.md) · [Release checklist](docs/RELEASE.md)

Contribute a reproducible bug report, fixture, client adapter, translation, template or registry connector. Include the operating system and client version that you actually tested.
