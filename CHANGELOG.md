# Changelog

## 1.2.0 · 2027-01-02

- Search connected tool names, server groups, labels, status and pages with Ctrl K or ⌘ K. Open the selected tool’s input schema without invoking it.
- Add a profile-specific offline catalog, local multi-word filtering, explicit cache clearing, per-listing fetch times and session navigation recovery. Prevent setup from cached entries.
- Diagnose or sync selected servers. Skip waiting batch items and retry only failures. Bind snapshot previews and diagnoses to the reviewed server set.
- Handle ambiguous assistant requests, protect values held in other profiles, check stale responses, reduce idle polling and improve theme contrast.
- Exercise the upgrade from 1.1.0 and add repeatability checks. See [release notes](docs/RELEASE-1.2.0.md) and [verification](docs/TESTING.md).

## 1.1.0 · 2027-01-02

- Ask Harbor in English or Chinese with Ctrl I or ⌘ I. Start offline. Review suggested actions, run a confirmed local utility or opt in to one model request.
- Find tools by task and runtime, compare up to three directory entries, and save frequent searches per profile.
- Keep model keys encrypted, prevent approval by model output, block sensitive metadata echoes and omit publisher-supplied header and variable defaults.
- Preserve both language and theme when preferences are changed in quick succession. Test the result after reopening the renderer.
- Verify the previous Windows 1.0.0 installation and catalog. Add a history and dependency review to the signed-out client workflow.
- Read the [release notes](docs/RELEASE-1.1.0.md), [security review](docs/SECURITY-REVIEW-1.1.0.md) and [test matrix](docs/TESTING-1.1.0.md) before installing. Live model inference, publisher signing and Apple notarization remain unverified or pending.

## 1.0.0 · 2027-01-01

Private distribution for evaluation. See the [verification matrix](docs/TESTING.md) and [installation notes](docs/INSTALL.md). No public release, trusted publisher signature or Apple notarization is implied.

### Tool library

- Save real Registry entries to a profile-specific wishlist. Open the source listing on demand or use the bundled, offline tools.
- Open **Downloads and updates** with Ctrl J or ⌘ J. Review available updates, restore imported packages and cancel an approved operation. A failed or canceled install leaves the prior entry intact.
- Check Node.js architecture, Node and npm versions and OS constraints before installing. Detect stale metadata results and reject redirected package directories.
- Move a wishlist along with a profile. Reject duplicate JSON keys. Confirm migrated programs again on the destination computer.

### Client compatibility and recovery

- Added selective removal after an AI client rewrites its preferences. Preview the affected keys, preserve external edits, and restore the resulting backup if needed.
- Matched Gemini CLI’s typed SSE entry and VS Code Local’s HTTP fallback. Rechecked Codex, Claude Code, Gemini CLI, Cursor Agent, Copilot CLI and VS Code CLI against isolated settings. Claude Desktop preserved its entry when signed out. Its authenticated protocol session remains unverified.
- Verified the OS credential write by reading it back before creating a catalog. Compile the test renderer separately and reject test bridge markers in production assets.

### Distribution

- Added native Windows ARM64 setup and portable archives, per-user upgrade checks for x64, WebView2 preflight, macOS disk images for Intel and Apple silicon, and Debian packages and tarballs for both Linux targets.
- Check real desktop startup, reopening, key storage, two MCP protocol generations, tool calls, resources and prompts. Added a six-target verification workflow, real CLI checks, portable profile test and offline Toolbox tests for npm, npx, Python, uvx and Docker.
- New `pnpm release:assemble` and `pnpm release:verify` scripts collect ten native files and one source archive into a checksummed directory. Neither command publishes anything.

**中文摘要**　新增按方案保存的心愿单、下载与更新面板、取消安装、处理器架构检查、跨平台迁移测试，以及客户端改写文件后的选择性撤销。更新了六种系统与处理器组合的原生打包和检查流程。Claude Desktop 登录后的协议握手仍待验证。

## 0.3.0 preview · 2027-01-01

First integrated build. The numbered milestones below describe the work combined in this preview. They are not claims of previous public releases.

### Local management

- Desktop UI with a local SQLite catalog, OS-protected storage, Chinese and English, themes, tray preferences and keyboard navigation.
- User-managed commands and public or authenticated remote endpoints. Real MCP stdio, Streamable HTTP and legacy SSE sessions.
- Three bundled offline MCP utilities, lifecycle controls, groups, favorites, tags, batch actions and searchable local events.

### Discovery and clients

- Official Registry search, bounded repository-star ranking, metadata lookup and cached results with provenance.
- Approval-bound package plans for npm, Python wheels and tagged Docker images. Managed package updates and reinstall flow.
- Seven file targets across six AI clients. Additive previews, encrypted backups, stale-file detection, rollback and isolated client tests.

### Diagnostics and migration

- MCP Doctor, reconnection guidance, periodic checks, process metrics and a schema-aware Playground with confirmation.
- Profiles, encrypted snapshots, secret-free variable migration and return to an earlier configuration that passed the protocol check.
- Windows x64 installer and portable archive. Experimental cross-builds for macOS and Debian-family Linux on x64 and ARM64. Native macOS and Linux validation is pending.
- The refreshed preview narrows Tailwind's file scan to renderer sources, verifies matching build assets from an extracted checkout and adds a Python wheel installation test. Use the checksums supplied alongside each build.

See [verification evidence](docs/TESTING.md) for actual coverage and exclusions.
