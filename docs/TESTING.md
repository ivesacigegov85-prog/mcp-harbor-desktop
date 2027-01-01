# Verification report · 测试报告

**MCP Harbor Desktop 0.3.0 preview · 2027-01-01**

Windows 10 Pro x64, build 19045, with WebView2. Build tools were Go 1.27.5, Node 24.22.3, pnpm 11.25.0 and NSIS 3.11. The checks below were performed locally. GitHub-hosted runners have not been used for this report.

| Check / 检查项 | Observed result / 结果 | Evidence / 记录 |
| --- | --- | --- |
| Offline Go core / 离线核心 | **84.7%** statement coverage, 80% gate passed | [Per-function coverage](verification/coverage-offline.txt) |
| Go core with optional checks / 含可选集成 | **28** top-level tests passed, including five protocol cases under one test. **85.7%** statement coverage | [Test output](verification/core-tests.txt) · [Coverage](verification/coverage.txt) |
| Go concurrency / 并发 | Race detector passed on Windows x64 with LLVM-MinGW clang | [Core tests](../internal/harbor/) |
| Renderer, offline / 离线界面 | 2 passed, 1 online check skipped | [Output](verification/ui-offline.txt) |
| Renderer, connected / 联网界面 | 3 passed, including live Registry lookup and cancellation at review | [Output](verification/ui-tests.txt) |
| Windows installer and zip / 安装和便携 | Both ran real stdio requests. Payload hashes matched. Isolated removal preserved an unrelated file | [Output](verification/windows-packages.txt) · [Script](../scripts/smoke.mjs) |
| Build checks / 构建检查 | TypeScript, production UI bundle, Go vet, module verification and actionlint v1.7.12 passed | [Build guide](DEVELOPMENT.md) · [Packaging](RELEASE.md) |

Coverage is Go statement coverage for `internal/harbor`. It includes transport, storage, lifecycle, configuration, package and diagnostic logic. It excludes the renderer, OS window bindings, builders and test harness. UI counts describe full workflows. They are not a line coverage estimate. Text logs in this directory have normalized whitespace and encoding.

## Platform status · 平台验证

| System | Artifact | What was exercised |
| --- | --- | --- |
| Windows 10 x64 | NSIS installer, portable zip | Real WebView2 window, bundled MCP, isolated persisted settings, native credential store, relaunch, keyboard navigation, installer payload, launch and uninstall |
| Windows 11 x64 | Same package | No run on this system |
| macOS x64 and ARM64 | Experimental app zips | Cross-build, Mach-O architecture, archive files and executable mode checked. No macOS run |
| Linux x64 and ARM64 | Experimental Debian packages | Cross-build, ELF architecture, Debian payload and file modes checked. No Linux run |

[Download and verify](INSTALL.md) · [SHA-256 manifest](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/blob/preview-builds/SHA256SUMS.txt)

Windows 安装程序在带空格的临时路径使用 `/S /ISOLATED` 测试，跳过注册表和开始菜单写入。安装版与便携版分别完成握手、列举四个工具、调用 `text_stats` 和关闭进程。卸载后保留无关文件。原生窗口测试使用独立用户数据目录，重新启动后读取先前保存的记录，快捷键可切换到工作台。测试未覆盖真实开始菜单注册、托盘长期驻留、跨版本就地升级或所有系统语言。所有预览包均无可信发行者签名，未进行 Apple 公证。

## Protocol and service verification · 协议与服务

- The [protocol suite](../internal/harbor/mcp_test.go) used actual child processes or local HTTP listeners and the official Go SDK. It covered stdio and Streamable HTTP with `2026-07-28`, plus legacy stdio, session-based HTTP and SSE with `2025-11-25`. Toolbox returned 4 tools, 1 resource and 1 prompt in each case. The Playground exercised input validation, approval, response display, resource reading and prompt retrieval.
- An opt-in connection to the public [OpenAI Docs MCP](https://developers.openai.com/learn/docs-mcp) negotiated `2026-07-28` and listed 5 tools. One captured listing took 299 ms. This is a single observation. No remote tool was invoked.
- The [Python check](../internal/harbor/wheel_test.go) generated its own wheel, created a virtual environment using Python 3.12.14 and installed the local file with pip and no index access. After explicit approval the console entry launched the bundled server, discovered four tools, one resource and one prompt, stopped and removed the managed environment. This run used pip. The uv branch remains unverified.
- The [official Registry](https://modelcontextprotocol.io/registry/about) returned `io.github.modelcontextprotocol/server-filesystem` v2.6.0 and package `@modelcontextprotocol/server-filesystem` with a Node requirement of `>=24` at test time. Public metadata can change. The browser test stopped before the external install. The [installer test](../internal/harbor/install_test.go) installed and ran a project-owned local npm fixture, rejected unapproved or reused plans, checked failure recovery and removed managed files. No external package or Docker image was installed by these checks.
- The [desktop UI test](../tests/ui.spec.ts) used Chromium with a separate Go host and real temporary storage. It covered all eight views at 760, 840, 1024 and 1440 pixels, two themes, two languages, event search, approval, client preview and restore, Doctor, snapshots and migration. [Recovery](../tests/recovery.spec.ts) covered a failed start, return to working settings and omission of protected values. The harness is excluded from release builds.

实测采用真实协议对端。在线测试只获取公开元数据和能力清单。npm 与 Python 安装测试均使用项目自制的离线包，未从公共包源安装第三方服务。尚未验证 uv、Docker 镜像安装、交互式 OAuth 或在另一台设备完整重建运行环境。外部命令、依赖和授权仍需要用户核对。

The source zip was extracted to a separate directory with spaces in the path. A frozen pnpm install, production build, Go vet, core tests and offline UI checks passed there. After restricting Tailwind scanning to the renderer, all seven embedded UI resources in the two builds matched by SHA-256. The developer build needs access to missing dependency metadata on first use. Installing the packaged app does not require pnpm.

## Client files and credentials · 客户端及凭据

The [seven file targets](ADAPTERS.md) were applied to temporary directories and restored. Tests covered unrelated fields, JSONC comments, byte order marks, CRLF, large numbers, conflicting entries, invalid input, stale previews, post-write edits and a multi-file failure. An isolated `CODEX_HOME` was also used with the installed Codex CLI 0.180.0-alpha.5.1. `codex mcp list --json` parsed both stdio and HTTP and the original file was restored byte for byte. See [client tests](../internal/harbor/clients_test.go) and [CLI verification](../internal/harbor/verification_test.go).

六个客户端的七种文件目标均通过隔离配置读写和恢复测试。其中 Codex 另由已安装的真实 CLI 读取。Claude Desktop、Claude Code、Cursor、VS Code 与 Gemini CLI 暂未分别做完整的客户端联调。未改动日常使用的客户端配置。

The [credential and launcher tests](../internal/harbor/safety_test.go) used a disposable record in Windows Credential Manager. The encrypted database was reopened and the launcher received its protected values. Test markers were checked against exported and persisted representations. See [data boundaries](../SECURITY.md). These checks cannot certify that arbitrary labels, arguments, paths or malicious server responses contain no sensitive information.

## Reproduce · 复测

Follow [development setup](DEVELOPMENT.md) and use an isolated checkout. Offline tests assume built dependencies, an installed browser and development tools. Some commands require a native toolchain. See [packaging](RELEASE.md) for installer prerequisites.

```sh
pnpm install --frozen-lockfile
go mod download
go mod verify
pnpm build
go vet ./...
pnpm coverage
go test -race -count=1 -timeout=240s ./internal/harbor
pnpm exec playwright install chromium
pnpm run test:ui
pnpm desktop
```

On Windows run `pnpm smoke` after packaging. The following PowerShell example opts into public network requests, a temporary credential-store round trip, execution of a local Codex CLI and a disposable Python environment. Set only the flags relevant to the test environment, in a disposable shell. For the Python check use Python 3.9+ with venv and pip or uv.

```powershell
$env:HARBOR_LIVE = '1'
$env:HARBOR_KEYRING_TEST = '1'
$env:HARBOR_CODEX_TEST = '1'
$env:HARBOR_PYTHON_TEST = '1'
go test -count=1 -timeout=300s -v '-coverprofile=build/all.cover' ./internal/harbor
go tool cover '-func=build/all.cover'
pnpm run test:ui
```

可选项会访问公开服务、在系统凭据库中创建并删除独立测试项、运行已安装的 Codex CLI 或创建临时 Python 虚拟环境。默认离线回归不启用这些选项。对外发布前应在每个声明支持的平台重新执行完整验证，记录具体的应用版本、系统版本、签名、安装、托盘、升级、回滚和卸载结果。
