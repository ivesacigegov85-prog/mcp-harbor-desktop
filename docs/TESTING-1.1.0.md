# Verification report · 测试报告

**MCP Harbor Desktop 1.1.0 · 2027-01-02** · [Installation · 安装](INSTALL.md) · [SHA-256](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/blob/v1.1-builds/SHA256SUMS.txt) · [Security review · 安全审查](SECURITY-REVIEW-1.1.0.md) · [1.0.0 archive · 历史记录](TESTING-1.0.0.md)

The [native packages](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53165519389) and [signed-out clients and audit](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53165531385) ran on the same Git tree `0fca02f3998f9ff8d41a3ddbb640e75387c02a08`. The [native input](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/tree/b6b06d52537462fba322fc0293bac70ad113ee79) and [client input](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/tree/fd19b3f9307c0655f0b44049a6539507728ff61b) have different parents. The deliverable source adds documentation and selected verification records. Go 1.27.5, Node.js 24.22.3, pnpm 11.25.0 and the committed lockfiles were used. Windows package builds use NSIS 3.11.

六项原生构建与测试、两项免登录客户端联调和一项安全检查通过。下表区分实际执行的检查、仅验证配置的场景和未验证的能力。模型只测离线流程与接口契约，第三方 MCP 只查公开目录和安装条件。

## Test inventory · 实测范围

| Check | Result | Evidence |
| --- | --- | --- |
| Default Windows Go suite | **43** top-level passes and **10** opt-in skips. Core statement coverage **87.2%** exceeds the 80% gate | [Results](verification/v11-core.txt) |
| Extended local checks | **47** passed, **6** skipped, **88.1%** coverage with five local client targets, OS key storage, the local Python wheel and uvx | [Client and runtime lines](verification/v11-core.txt) |
| Playwright and Go test host | **7 passed** locally with two public directory checks. On the hosted x64 Windows, x64 Linux and Apple silicon jobs, **5 passed** and the two network checks were skipped per job | [Local UI](verification/v11-core.txt) · [Hosted jobs](verification/v11-hosted.txt) |
| Build and concurrency | Production TypeScript and Vite builds, go vet, Go module verification, race detector, dependency and Git history checks passed | [Security review](SECURITY-REVIEW-1.1.0.md) |
| Packages | Six native hosts. Ten downloadable platform files. Two independent Windows x64 build outputs exercised locally | [Native checks and SHA-256](verification/v11-hosted.txt) · [Downloaded Windows package](verification/v11-windows.txt) |

Coverage is Go statement coverage for `internal/harbor`. It excludes the WebView, packaging scripts, renderer and separate test host. The selected output excerpts use LF and omit environment paths. Network results reflect the queries made on the test date.

## Ask Harbor and Discover · 助手与商店

- [Bilingual workflows](../tests/assistant.spec.ts) exercised keyboard focus, Chinese and English, a 760-pixel dark window, a canceled call, a confirmed `text_stats` result, a Shanghai time call, negative phrasing, follow-up selection, two preselected clients and migration preview. Saving and removing a synthetic profile key and canceling the cloud consent dialog required no provider traffic.
- [Provider contracts](../internal/harbor/assistant_test.go) use a controlled HTTP transport. It checks the serialized request, model identifiers, response schema, consent, refusal of extra fields, redirects, error mapping, secret protection and stale results. No model, model weights, API account, cloud billing or real inference was used.
- Two live tests queried the [official Registry](https://registry.modelcontextprotocol.io/), compared actual listings, saved a search and checked installation requirements. The installation was canceled. The offline tests checked the wishlist, both themes, the download center, navigation, recovery and export. A [rapid preference write test](../tests/preferences.spec.ts) checks that language and theme both survive a reload.

助手默认离线。验证了真实的内置 MCP 工具调用与取消，对可选模型只验证请求、响应和异常处理。没有将接口测试等同于模型推理。商店实时数据只用于搜索、比较和安装前检查。

## Native targets · 平台验证

| Host | Deliverable | Core | Actual checks |
| --- | --- | --- | --- |
| Windows 10 Pro 19045 x64 | Per-user setup and portable ZIP | 87.2% offline | Isolated installation of locally built and downloaded x64 packages, conflict handling, hashes, protocol, uninstall and unrelated file preservation |
| [Windows Server 2025 Datacenter x64](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53165519389/job/164635538989) | EXE, ZIP | 87.8% | 1.0.0 to 1.1.0 upgrade, original encrypted catalog reopened twice, shortcut, registration, cleanup, renderer suite |
| [Windows 11 Enterprise ARM64](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53165519389/job/164635539053) | EXE, ZIP | 88.0% | Install, same-version reinstall, registration, shortcut, launch, uninstall and preservation of unrelated files |
| [macOS 15.8.3 Apple silicon](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53165519389/job/164635538716) | DMG | 87.3% | Mounted image, copied app, signature and deployment checks, real window and renderer suite |
| [macOS 15.8.3 Intel](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53165519389/job/164635538968) | DMG | 87.3% | Mounted image, copied app, signature and deployment checks, real window and launch checks |
| [Ubuntu 24.04.5 x64](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53165519389/job/164635539021) | DEB, tar.gz | 87.5% | Installed package, verified WebKit policy, launch, tarball parity, package removal, Docker and renderer suite |
| [Ubuntu 24.04.5 ARM64](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53165519389/job/164635538970) | DEB, tar.gz | 87.5% | Installed package, verified WebKit policy, launch, tarball parity and package removal |

The [native check](../scripts/native-smoke.mjs) waits for the encrypted event emitted by the first successful library render, verifies a second-instance handoff and reopens the catalog. Windows uses WebView2. A temporary Keychain on macOS and an isolated Secret Service on Linux protected the test keys. Ubuntu used Xvfb. The tarball test compares its executable with the installed DEB binary. The tarball alone was not launched under every sandbox policy.

Windows 10 本机实测覆盖安装器、便携程序和进程协议。Windows 11 ARM64 和 Server 2025 x64 另测原生窗口。macOS 从磁盘映像复制到临时目录再运行，Ubuntu 使用虚拟显示器。Server 2025 的结果不计为 Windows 11 x64 实测。

## Client results · 客户端联调

The [interop test](../internal/harbor/interop_test.go) writes the actual adapter output into a disposable home. Its process and loopback endpoints serve this project’s Toolbox with the official Go SDK and record method names. A client that merely reads configuration is reported separately from one that sends protocol requests.

| Client | Actual exercise | Limit |
| --- | --- | --- |
| OpenAI Codex CLI 0.180.0-alpha.5.1 | Windows 10. `mcp list` plus `app-server` and `mcpServerStatus/list`. Observed tools and resources discovery on stdio and HTTP | No legacy SSE entry |
| Claude Code 2.1.358 | Windows 10. `claude mcp list` reached tools/list on stdio, HTTP and SSE. The client changed its own file. Full restore was blocked and selective removal and recovery passed | No model session |
| Gemini CLI 0.74.1 | Windows 10. `gemini mcp list` initialized and pinged all three endpoints. SSE requires an explicit type | No tools/list claimed |
| [Cursor Agent 2026.12.29-c9d2c23](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53165531385/job/164635576254) | Ubuntu x64. `cursor-agent mcp list` initialized and listed tools, resources and prompts on all three transports | CLI only. No editor chat |
| VS Code · Copilot CLI 1.0.129 | Windows 10. `copilot mcp list` and `mcp get` confirmed enabled user entries and transport values | Configuration only. No MCP requests observed |
| [VS Code Local 1.151.1](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53165531385/job/164635576316) | Windows 10 and hosted Windows. The real editor CLI added another entry to JSONC with `--add-mcp`. Generated entries survived its rewrite, removal and exact recovery | File behavior only. SSE uses HTTP negotiation |
| [Claude Desktop 20.12914.0](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53165531385/job/164635576316) | Official Windows program, vendor signature checked. It launched signed out and retained the generated stdio entry when rewriting its file. Selective removal and reversal passed | **Handshake and tool discovery pending**. No user login |

免登录联调按实际观察分级。Codex、Claude Code、Cursor Agent 取得工具列表，Gemini CLI 完成握手与 ping。两种 VS Code 目标只确认文件读取或重写。Claude Desktop 已确认免登录启动与配置保留，协议握手和发现工具仍待验证。未运行已登录会话，也未将账户带到测试机。

[File round trips](../internal/harbor/clients_test.go) and [selective recovery](../internal/harbor/detach_test.go) cover supported transports, conflict, malformed or duplicated content, stale approval, client rewrite, JSONC comments, rollback of a failed batch and exact restoration. UI tests edit a real file under the test host’s disposable directory and verify both the selective removal and the original bytes after reversal. No real user configuration is a test fixture.

## Real protocols and package lifecycle · 协议与安装

- [Five integration cases](../internal/harbor/mcp_test.go) exercised stdio and Streamable HTTP with `2026-07-28`, legacy stdio, session-based HTTP and SSE with `2025-11-25`. Each discovered four tools, one resource and one prompt. [Package smoke tests](../scripts/smoke.mjs) drove both protocol generations through tool call, resource read, prompt retrieval and graceful exit.
- [Offline npm lifecycle](../internal/harbor/library_test.go) used a repository-owned launcher and controlled metadata. Real npm installed local code with network and lifecycle scripts disabled. The test started 1.0.0, upgraded to 1.0.1 in a separate slot, rolled back, exported, imported into a fresh catalog, confirmed again, reinstalled and removed the package. At each of the four stages Toolbox answered `text_stats`.
- [Python wheel](../internal/harbor/wheel_test.go) and [npx, uvx and Docker tests](../internal/harbor/runtimes_test.go) use local launchers. Windows used uv and uvx 0.14.0. Linux built an offline scratch image with the project’s static test binary, then started it with `--pull=never`. No third-party MCP package, registry image or external runtime payload was installed by these server tests.
- The same [Windows export](../internal/harbor/testdata/portable-profile.json) was checked and imported on every native target. Each verified a fresh identity, a saved public listing, launch blocked until review and a real tool call. The export contains no program binaries, personal settings or credentials.

只使用随项目提供的 MCP 工具做安装和执行测试。安装链路中的包来自项目自己的离线测试夹具，版本查询使用受控元数据。另有真实目录查询、环境检查和安装前取消。未安装第三方 MCP，未验证任意第三方依赖、安装脚本、在线镜像拉取或付费接口。

## Failures investigated · 验证失败复核

| Symptom | Finding and regression check |
| --- | --- |
| A new assistant test added a previous `text_stats` record to the shared disposable session | Count exactly one new call relative to the existing count. Both tests passed together |
| [Windows renderer stayed dark](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53164216363/job/164631587461) | Two preferences could overwrite each other if the language changed before the theme write returned. Reproduced locally on the earlier build. Serialize writes and merge into the last successful record. Both preferences were checked after reloading. The updated suite passed on all three renderer jobs |
| The local optional Python checks first reported missing dependencies | The command resolved to the Windows app execution alias. Prioritized Python 3.12.14 in the test process only. Both the local wheel and uvx tests then passed with uv 0.14.0 offline |

## Remaining boundaries · 待验证

- Windows 11 x64, Windows 10 ARM, additional macOS versions, other Linux distributions, screen readers, hardware GPU combinations, long-duration and power-loss recovery testing remain open. The system tray had a manual Windows 10 check on [1.0.0](TESTING-1.0.0.md). It is not claimed as a new cross-platform manual check here.
- Windows binaries are unsigned. macOS uses ad hoc signatures without Apple notarization. Local and hosted executable hashes differ. Verify the specific download against its manifest.
- Third-party MCP installation, interactive account authorization, authenticated clients and live Ollama or OpenAI inference are outside this run. Allowing a model to choose a tool was not tested. These are functional checks and a maintainer review.

Windows 11 x64、真实模型、第三方 MCP 安装、登录后联调及长期稳定性仍待验证。配置读取、协议握手、工具发现与实际工具调用分别记录。没有完成独立安全审计、可信发行者签名或 Apple 公证。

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

On Windows run `pnpm smoke`. See [release engineering](RELEASE.md) for the hosted native checks, checksum verification and collection. Only enable `HARBOR_LIVE=1` for the renderer when allowing public metadata queries. The Go test suite has additional opt-in live checks. `HARBOR_KEYRING_TEST=1` exercises a disposable OS key. `HARBOR_PYTHON_TEST=1` and `HARBOR_UVX_TEST=1` require the corresponding runtimes. `HARBOR_QA_CLIENTS` selects isolated client probes. The signed-out Desktop and Docker checks require disposable hosted runners.
