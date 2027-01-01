# Verification report · 测试报告

**MCP Harbor Desktop 1.2.0 · 2027-01-01 UTC** · [1.1.0](TESTING-1.1.0.md) · [1.0.0](TESTING-1.0.0.md) · [Security review](SECURITY-REVIEW.md)

## Results · 实测结论

本次验证在六个 GitHub 原生环境构建了十个应用包。Windows 10 x64 另行复测了其中的安装程序与便携包。Windows 和 Linux 最终各完成 700 次关键流程复测，全部通过。较早一次 Windows 并发压测出现 3 次超时，见[失败复核](#failures-investigated)。通过率只适用于表内样本，不代表所有用户环境的可靠性或产品综合评分。

| Scope | Observed result | Evidence |
| --- | --- | --- |
| Native packages | 6/6 hosted jobs, 10 distributable files | [Build](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53185957894) · [Extracts](verification/v12-hosted.txt) |
| Windows 10 x64 | Production build, vet, smoke and both downloaded x64 bundles passed | [Installer and protocol checks](verification/v12-windows.txt) |
| Windows 10 core | 88.3% default statement coverage. Extended run with a temporary OS key, local packages and five client targets reached 89.1%, 55 top-level tests passed, 6 optional skips | [Local details](verification/v12-core.txt) |
| Linux x64 | 87.8% default statement coverage. `go test -race` passed in 21.932 s | [Reliability](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53186070064/job/164700501501) |
| Final repetitions | 700/700 on Windows 10 x64 in 479.414 s, 700/700 on Ubuntu x64. Each system ran seven cases 100 times each | [Windows](verification/v12-core.txt) · [Linux](verification/v12-hosted.txt) |
| Renderer | Windows 10 x64 11/11 with Registry metadata. On hosted Windows x64, Ubuntu x64 and macOS ARM64, each passed 8/8 offline cases with three network cases skipped | [Browser checks](../tests) |
| Theme text | 14 selected token pairs per theme. Minimum WCAG contrast ratio of 4.80 in light mode and 4.89 in dark mode | [Measured pairs](../tests/display.spec.ts) |

The repeated cases cover config round trips, drift and conflicts, lifecycle with rollback, migration, snapshot approval invalidation, assistant confirmation language and compensating restoration. These are deterministic regression checks. They do not estimate the probability that a third-party package or model will work. Core coverage measures Go statements in `internal/harbor`, with a release gate of 80%. No UI or product-wide percentage is inferred from it.

## Changes exercised · 本轮重点

- [Quick Find](../tests/navigation.spec.ts) and [batch selection](../tests/batch.spec.ts) covered bilingual keyboard navigation, real Toolbox discovery by name, scoped diagnostics, client handoff, individual results and retry. Selecting a tool opened its parameter form. It required a separate confirmed call.
- [Catalog checks](../tests/navigation.spec.ts) used public Registry metadata, page history, local filtering and cache removal. Offline records require an online refresh for setup. The Go suite also checks profile separation, late responses after a clear and sensitive input in other profiles.
- [Display checks](../tests/display.spec.ts) compared browser-resolved colors and idle polling at a width of 760 pixels. The comparison covers the selected text pairs only. It is not a full accessibility audit.
- Snapshot review binds approval to the current service state. The tests distinguish an unrelated preference change from a server edit. Negative or conditional assistant text does not authorize a mutation.

按名称打开工具、离线浏览、批量诊断、失败重试和配置恢复均使用隔离环境。界面覆盖中英文、键盘、两套主题和 760 像素窗口。三项联网用例只访问公开目录并在安装前取消。

## Ask Harbor and Discover · 助手与商店

- [Bilingual workflows](../tests/assistant.spec.ts) exercised keyboard focus, Chinese and English, a 760-pixel dark window, a canceled call, a confirmed `text_stats` result, a Shanghai time call, negative phrasing, follow-up selection, two preselected clients and migration preview. Saving and removing a synthetic profile key and canceling the cloud consent dialog required no provider traffic.
- [Provider contracts](../internal/harbor/assistant_test.go) use a controlled HTTP transport. It checks the serialized request, model identifiers, response schema, consent, refusal of extra fields, redirects, error mapping, secret protection and stale results. No model, model weights, API account, cloud billing or real inference was used.
- Three live tests queried the [official Registry](https://registry.modelcontextprotocol.io/), compared actual listings, saved a search and checked installation requirements. The installation was canceled. The offline tests checked the wishlist, both themes, the download center, navigation, recovery and export. A [rapid preference write test](../tests/preferences.spec.ts) checks that language and theme both survive a reload.

助手默认离线。验证了真实的内置 MCP 工具调用与取消，对可选模型只验证请求、响应和异常处理。没有将接口测试等同于模型推理。商店实时数据只用于搜索、比较和安装前检查。

## Native targets · 平台验证

The [native workflow](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53185957894) built [2ddb958](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/commit/2ddb958279ca1c002e6294a24e77082281301821). The [client and reliability workflow](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53186070064) used [76df317](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/commit/76df3171d6230ef6a27b5b8e7f832288a7ee0ac4), adding Linux build headers to the separate verification job. The source release adds documentation, evidence and real captures. The shipped runtime, packaging code and dependency inputs match the native run.

| Runner | Core statements | Verified on the hosted machine |
| --- | --- | --- |
| [Windows Server 2025 x64](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53185957894/job/164700340221) | 88.8% | Per-user 1.1.0 → 1.2.0, existing encrypted catalog reopened twice, portable ZIP, Start menu and uninstall |
| [Windows 11 ARM64](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53185957894/job/164700340538) | 89.0% | Per-user install, reinstall of 1.2.0, portable ZIP and uninstall |
| [macOS 15.8.3 ARM64](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53185957894/job/164700340648) | 88.4% | DMG, copy, ad hoc signature, temporary keychain and application launch |
| [macOS 15.8.3 Intel](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53185957894/job/164700340738) | 88.4% | Same checks on Intel hardware |
| [Ubuntu 24.04.5 x64](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53185957894/job/164700340638) | 88.5% | DEB, tarball, Xvfb desktop, temporary keyring, purge |
| [Ubuntu 24.04.5 ARM64](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53185957894/job/164700340533) | 88.5% | DEB, tarball, Xvfb desktop, temporary keyring, purge |

Each job verified an actual desktop launch, single-instance behavior, encrypted reopening, both Toolbox protocol generations and a cross-platform profile restore. The published installers retain their platform-specific checksums in the [selected job output](verification/v12-hosted.txt).

## Client results · 客户端联调

The [interop test](../internal/harbor/interop_test.go) writes the actual adapter output into a disposable home. Its process and loopback endpoints serve this project’s Toolbox with the official Go SDK and record method names. A client that merely reads configuration is reported separately from one that sends protocol requests.

| Client | Actual exercise | Limit |
| --- | --- | --- |
| OpenAI Codex CLI 0.180.0-alpha.5.1 | Windows 10. `mcp list` plus `app-server` and `mcpServerStatus/list`. Observed tools and resources discovery on stdio and HTTP | No legacy SSE entry |
| Claude Code 2.1.358 | Windows 10. `claude mcp list` reached tools/list on stdio, HTTP and SSE. The client changed its own file. Full restore was blocked and selective removal and recovery passed | No model session |
| Gemini CLI 0.74.1 | Windows 10. `gemini mcp list` initialized and pinged all three endpoints. SSE requires an explicit type | No tools/list claimed |
| [Cursor Agent 2026.12.29-c9d2c23](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53186070064/job/164700501781) | Ubuntu x64. `cursor-agent mcp list` initialized and listed tools, resources and prompts on all three transports | CLI only. No editor chat |
| VS Code · Copilot CLI 1.0.129 | Windows 10. `copilot mcp list` and `mcp get` confirmed enabled user entries and transport values | Configuration only. No MCP requests observed |
| [VS Code Local 1.151.1](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53186070064/job/164700501836) | Windows 10 and hosted Windows. The real editor CLI added another entry to JSONC with `--add-mcp`. Generated entries survived its rewrite, removal and exact recovery | File behavior only. SSE uses HTTP negotiation |
| [Claude Desktop 20.12914.0](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53186070064/job/164700501836) | Official Windows program, vendor signature checked. It launched signed out and retained the generated stdio entry when rewriting its file. Selective removal and reversal passed | **Handshake and tool discovery pending**. No user login |

免登录联调按实际观察分级。Codex、Claude Code、Cursor Agent 取得工具列表，Gemini CLI 完成握手与 ping。两种 VS Code 目标只确认文件读取或重写。Claude Desktop 已确认免登录启动与配置保留，协议握手和发现工具仍待验证。未运行已登录会话，也未将账户带到测试机。

[File round trips](../internal/harbor/clients_test.go) and [selective recovery](../internal/harbor/detach_test.go) cover supported transports, conflict, malformed or duplicated content, stale approval, client rewrite, JSONC comments, rollback of a failed batch and exact restoration. UI tests edit a real file under the test host’s disposable directory and verify both the selective removal and the original bytes after reversal. No real user configuration is a test fixture.

## Real protocols and package lifecycle · 协议与安装

- [Five integration cases](../internal/harbor/mcp_test.go) exercised stdio and Streamable HTTP with `2026-07-28`, legacy stdio, session-based HTTP and SSE with `2025-11-25`. Each discovered four tools, one resource and one prompt. [Package smoke tests](../scripts/smoke.mjs) drove both protocol generations through tool call, resource read, prompt retrieval and graceful exit.
- [Offline npm lifecycle](../internal/harbor/library_test.go) used a repository-owned launcher and controlled metadata. Real npm installed local code with network and lifecycle scripts disabled. The test started 1.0.0, upgraded to 1.0.1 in a separate slot, rolled back, exported, imported into a fresh catalog, confirmed again, reinstalled and removed the package. At each of the four stages Toolbox answered `text_stats`.
- [Python wheel](../internal/harbor/wheel_test.go) and [npx, uvx and Docker tests](../internal/harbor/runtimes_test.go) use local launchers. Windows used uv and uvx 0.14.0. Linux built an offline scratch image with the project’s static test binary, then started it with `--pull=never`. No third-party MCP package, registry image or external runtime payload was installed by these server tests.
- The same [Windows export](../internal/harbor/testdata/portable-profile.json) was checked and imported on every native target. Each verified a fresh identity, a saved public listing, launch blocked until review and a real tool call. The export contains no program binaries, personal settings or credentials.

只使用随项目提供的 MCP 工具做安装和执行测试。安装链路中的包来自项目自己的离线测试夹具，版本查询使用受控元数据。另有真实目录查询、环境检查和安装前取消。未安装第三方 MCP，未验证任意第三方依赖、安装脚本、在线镜像拉取或付费接口。

## Failures investigated

- The initial Windows run on a concurrently loaded machine passed 697 of 700 executions. Three `TestLifecycleAndRollback` executions hit the shared 12-second limit at `hub_test.go` lines 86 or 106. An earlier coverage process also exceeded its three-minute limit. The final Windows repetition run passed 700/700 with the same per-case deadline. Standard coverage measured 88.3% in 42.458 s. Heavy load remains a risk. A passing rerun alone does not prove a specific root cause.
- Earlier UI runs exposed a color parser that did not handle shorthand CSS, a test-host port collision and a stale review caused by a preference change. The harness now uses browser-resolved colors and separates health checks from browser navigation. Review checks distinguish configuration changes from presentation changes. The final live and hosted offline suites passed.
- A Linux vet job initially lacked native desktop headers. The separate reliability workflow installs the required libraries on its disposable runner. The replacement job passed including full vet, repetitions and the race detector.

并发高负载下的超时记录保留在报告里。没有放宽单项回滚测试的时限。界面用例、构建依赖和快照复核问题分别修正后重跑。验证仅涵盖已列出的系统、传输方式和交互路径。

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
