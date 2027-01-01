# Verification report · 测试报告

**MCP Harbor Desktop 1.0.0 · 2027-01-01** · [Install / 安装](INSTALL.md) · [SHA-256](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/blob/v1-builds/SHA256SUMS.txt)

All six [native jobs](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53140747720) and both [signed-out client jobs](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53140765908) passed. They used the same source tree `5beea1addcec6b200e2d63606159da66e40c0100`. The [package input](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/tree/c1e7e7e2598932e2461ee8c945275289d513b28e) and [client input](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/tree/5be5c82d472952f91bf624ba83d8dced0794b100) are separate commits. The main branch additionally includes the completed reports and documentation. The native builds use Go 1.27.5, Node 24.22.3, pnpm 11.25.0 and the committed lockfiles. Windows packaging uses NSIS 3.11.

六组原生任务和两组免登录客户端任务通过。下表分别说明实际验证的系统、操作与边界。安装包来自原生构建任务，源码归档还包含本报告和使用文档。发布范围限定为私有仓库。

## Test inventory · 测试范围

| Check / 检查 | Result / 结果 | Evidence / 记录 |
| --- | --- | --- |
| Windows 10 x64 offline suite | **85.6%** core statement coverage, 80% gate passed | [Coverage](verification/coverage-offline.txt) |
| Extended Windows suite | **44** top-level tests passed and two platform-specific tests skipped locally. **86.6%** core coverage. The two skipped checks passed on separate hosted systems | [Tests](verification/core-tests.txt) · [Coverage](verification/coverage.txt) |
| Renderer | Offline 3 passed and 1 network check skipped. Live run 4 passed. Both themes and languages, 760–1440 px, shortcuts, backups and migration | [Offline](verification/ui-offline.txt) · [Live](verification/ui-tests.txt) |
| Concurrency and build | Windows Go race detector passed with LLVM-MinGW clang. Go tests, vet, module verification, tidy diff, TypeScript, Vite and actionlint v1.7.12 passed | [Race output](verification/race.txt) · [Build](DEVELOPMENT.md) |
| Packaging | All six native jobs reached the rendered library, exercised a second launch and reopened the encrypted catalog | [Selected job lines](verification/native.txt) |
| Client integration | Seven configuration targets, six client families. Different evidence levels are shown below | [Vendor checks](verification/signed-out.txt) · [Local checks](verification/core-tests.txt) |

Coverage measures statements in `internal/harbor`. The renderer, OS window bindings, package builders and test host are excluded. The offline gate uses atomic coverage. Hosted tests use the platform’s Go test coverage output. Test text is normalized to UTF-8 and LF. The hosted excerpts retain selected result lines and remove machine paths. Upstream data can change.

覆盖率按核心 Go 包的语句计数。界面按实际流程验证。没有将前端、窗口封装或打包程序算入核心覆盖率。联网结果仅代表本次检查。

## Native targets · 平台实测

| Host / 运行环境 | Deliverable | Core | What ran |
| --- | --- | --- | --- |
| Windows 10 Pro 19045 x64 | Installer and portable ZIP | 85.6% offline | [Local package](verification/windows-packages.txt) and [downloaded x64 binaries](verification/distributed-windows.txt) both passed isolated install, file conflict, stdio, uninstall and unrelated file preservation. Native WebView2 checks below |
| [Windows Server 2025 Datacenter x64](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53140747720/job/164557722580) | Per-user EXE, ZIP | 86.3% | 0.3.0 → 1.0.0 upgrade, old encrypted catalog opened twice, Start menu, uninstall registration, six cleanup checks, renderer suite |
| [Windows 11 Enterprise ARM64](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53140747720/job/164557722512) | Per-user EXE, ZIP | 86.4% | Install, same-version reinstall, registration, shortcut, launch, removal and data preservation |
| [macOS 15.8.3 Apple silicon](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53140747720/job/164557722502) | DMG | 85.7% | Mounted image, Applications link, copied .app, ad hoc signature check, real window and renderer suite |
| [macOS 15.8.3 Intel](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53140747720/job/164557722486) | DMG | 85.7% | Same disk and launch checks, including legacy Mach-O deployment record |
| [Ubuntu 24.04.5 x64](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53140747720/job/164557722529) | DEB, tar.gz | 85.9% | Installed package, checked desktop entry and dependencies, launched with Xvfb, matched tar executable, purged package. Docker and renderer suite passed |
| [Ubuntu 24.04.5 ARM64](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53140747720/job/164557722146) | DEB, tar.gz | 85.9% | Installed package, checked desktop entry and libraries, confirmed launch under Xvfb, compared tar executable and purged package |

The native checks used the system credential service on each runner, with a temporary Keychain on macOS and an isolated Secret Service on Linux. The production build emits one encrypted activity record when the library first loads in the webview. The [native check](../scripts/native-smoke.mjs) verifies this signal, second-instance handoff and reopening. Windows used WebView2. Ubuntu used GTK 4.14.5 and WebKitGTK 2.52.6. The tar tests compare the application executable byte for byte with the installed Debian package. Running an unpacked tarball under every desktop policy remains unverified.

**Local Windows 10 exercise.** A separate locally built production executable used a disposable profile. The UI showed version 1.0.0. Ctrl J opened downloads, Ctrl 5 opened Playground, and the signed-out Toolbox returned four tools, one resource and one prompt. The operator reviewed and invoked `current_time`. The desktop stayed alive with its child while hidden to the tray and was restored by another launch. After disabling the tray preference and exiting, both processes ended. Relaunch preserved dark mode and the five activity entries. The temporary credential was removed. The hosted installer and portable ZIP were independently downloaded and rechecked on the same machine. Their binary hashes differ from the local build and are recorded separately.

Windows 10 的交互验证用本机构建。另取回拟交付的 GitHub 构建，使用相同版本的安装检查脚本复核。Windows 11 ARM64 与 Server 2025 x64 使用独立托管系统。macOS 安装到临时应用目录，Linux 使用虚拟显示器。没有把 Windows Server 当作 Windows 11 x64 实测。

## Client results · 客户端联调

The [interop test](../internal/harbor/interop_test.go) writes the actual adapter output into a disposable home. Its process and loopback endpoints serve this project’s Toolbox with the official Go SDK and record method names. A client that merely reads configuration is reported separately from one that sends protocol requests.

| Client | Actual exercise | Limit |
| --- | --- | --- |
| OpenAI Codex CLI 0.180.0-alpha.5.1 | Windows 10. `mcp list` plus `app-server` and `mcpServerStatus/list`. Observed tools and resources discovery on stdio and HTTP | No legacy SSE entry |
| Claude Code 2.1.358 | Windows 10. `claude mcp list` reached tools/list on stdio, HTTP and SSE. The client changed its own file. Full restore was blocked and selective removal and recovery passed | No model session |
| Gemini CLI 0.74.1 | Windows 10. `gemini mcp list` initialized and pinged all three endpoints. SSE requires an explicit type | No tools/list claimed |
| [Cursor Agent 2026.12.29-c9d2c23](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53140765908/job/164557777457) | Ubuntu x64. `cursor-agent mcp list` initialized and listed tools, resources and prompts on all three transports | CLI only. No editor chat |
| VS Code · Copilot CLI 1.0.129 | Windows 10. `copilot mcp list` and `mcp get` confirmed enabled user entries and transport values | Configuration only. No MCP requests observed |
| [VS Code Local 1.151.1](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53140765908/job/164557777213) | Windows 10 and hosted Windows. The real editor CLI added another entry to JSONC with `--add-mcp`. Generated entries survived its rewrite, removal and exact recovery | File behavior only. SSE uses HTTP negotiation |
| [Claude Desktop 20.12914.0](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53140765908/job/164557777213) | Official Windows program, vendor signature checked. It launched signed out and retained the generated stdio entry when rewriting its file. Selective removal and reversal passed | **Handshake and tool discovery pending**. No user login |

免登录联调按实际观察分级。Codex、Claude Code、Cursor Agent 取得工具列表，Gemini CLI 完成握手与 ping。两种 VS Code 目标只确认文件读取或重写。Claude Desktop 已确认免登录启动与配置保留，协议握手和发现工具仍待验证。未运行已登录会话，也未将账户带到测试机。

[File round trips](../internal/harbor/clients_test.go) and [selective recovery](../internal/harbor/detach_test.go) cover supported transports, conflict, malformed or duplicated content, stale approval, client rewrite, JSONC comments, rollback of a failed batch and exact restoration. UI tests edit a real file under the test host’s disposable directory and verify both the selective removal and the original bytes after reversal. No real user configuration is a test fixture.

## Real protocols and package lifecycle · 协议与安装

- [Five integration cases](../internal/harbor/mcp_test.go) exercised stdio and Streamable HTTP with `2026-07-28`, legacy stdio, session-based HTTP and SSE with `2025-11-25`. Each discovered four tools, one resource and one prompt. [Package smoke tests](../scripts/smoke.mjs) drove both protocol generations through tool call, resource read, prompt retrieval and graceful exit.
- An opt-in [OpenAI Docs MCP](https://developers.openai.com/learn/docs-mcp) query negotiated `2026-07-28`, listed five tools and recorded 290 ms for that listing. No remote tool was called. A live [official Registry](https://registry.modelcontextprotocol.io/) query returned Filesystem 2.6.0. The UI checked requirements and canceled before installation.
- [Offline npm lifecycle](../internal/harbor/library_test.go) used a repository-owned launcher and controlled metadata. Real npm installed local code with network and lifecycle scripts disabled. The test started 1.0.0, upgraded to 1.0.1 in a separate slot, rolled back, exported, imported into a fresh catalog, confirmed again, reinstalled and removed the package. At each of the four stages Toolbox answered `text_stats`.
- [Python wheel](../internal/harbor/wheel_test.go) and [npx, uvx and Docker tests](../internal/harbor/runtimes_test.go) use local launchers. Windows used uv and uvx 0.14.0. Linux built an offline scratch image with the project’s static test binary, then started it with `--pull=never`. No third-party MCP package, registry image or external runtime payload was installed by these server tests.
- The same [Windows export](../internal/harbor/testdata/portable-profile.json) was checked and imported on every native target. Each verified a fresh identity, a saved public listing, launch blocked until review and a real tool call. The export contains no program binaries, personal settings or credentials.

只使用随项目提供的 MCP 工具做安装和执行测试。安装链路中的包来自项目自己的离线测试夹具，版本查询使用受控元数据。另有真实目录查询、环境检查和安装前取消。未安装第三方 MCP，未验证任意第三方依赖、安装脚本、在线镜像拉取或付费接口。

## Failures checked again · 失败复核

| Earlier symptom | Fix and repeat check |
| --- | --- |
| Valid package entry rejected with aliased temporary paths | Validate entries relative to open roots. macOS and Windows tests passed |
| macOS keychain delay and Intel deployment record | Use a temporary default keychain with the runner’s existing home. Accept both documented Mach-O deployment records. Verify the copied app before launch |
| WebKit failed to start under restricted Linux namespaces | The Debian package installs an application-specific AppArmor rule. Both Ubuntu jobs rendered and reopened the catalog |
| [A renderer assertion raced a dialog and a Windows upgrade left a pending cleanup check](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53139831344) | Bind the assertion to the removal dialog’s accessible name. Retry deletion during the NSIS handoff and wait for six concrete filesystem and registry results. All three renderer jobs and both Windows jobs passed on the [new run](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53140747720) |

## Remaining boundaries · 待验证

- Windows 11 x64, Windows 10 ARM, other macOS versions, other distributions, interactive tray menus outside Windows, screen readers, hardware GPU behavior, overnight use and power-loss recovery remain unverified. The package’s minimum OS value is a build target.
- There is no trusted Windows publisher signature, Apple Developer ID signature or notarization. Gatekeeper or enterprise policy can block a download. No public tag or GitHub Release was created.
- Third-party server installation, interactive authorization and authenticated client sessions were left out. Tool discovery is separate from an end-user model choosing and executing a tool. These results are functional verification, without an independent security audit.

Windows 11 x64 等未测系统、长期运行、第三方安装与账户授权均不计入通过项。私有构建没有可信发行者签名或 Apple 公证。

## Reproduce · 复现

Use the [development guide](DEVELOPMENT.md) with a disposable profile. Typical offline commands are below. The race detector requires a compatible C compiler.

```sh
pnpm install --frozen-lockfile
pnpm build
go mod verify
go vet ./...
go test -count=1 ./...
pnpm coverage
go test -race -count=1 -timeout 600s ./internal/harbor
pnpm exec playwright install chromium
pnpm run test:ui
pnpm desktop
```

On Windows run `pnpm smoke`. See [release engineering](RELEASE.md) for the hosted native checks, checksum verification and collection. Set `HARBOR_LIVE=1` only when external metadata queries and a public read-only capability check are intended. `HARBOR_KEYRING_TEST=1` exercises a disposable system key. `HARBOR_PYTHON_TEST=1` and `HARBOR_UVX_TEST=1` require their corresponding runtimes. `HARBOR_QA_CLIENTS` is an explicit list of isolated client probes. The signed-out Desktop and Docker tests require disposable hosted runners.
