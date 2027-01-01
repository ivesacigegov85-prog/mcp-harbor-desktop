# MCP Harbor Desktop 1.2.0

[Download · 下载](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/releases/tag/v1.2.0) · [Mirror · 备用下载](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/tree/v1.2-builds) · [Install · 安装](INSTALL.md) · [Verification · 测试](TESTING.md) · [Review · 安全](SECURITY-REVIEW.md)

## 中文

**从一个工具名直接进入调试工作台。** 启动内置 Harbor Toolbox，按 **Ctrl K** 或 **⌘ K**，输入 `text stats`，用上下键选中结果并回车。先检查参数，再决定是否调用。

- **断网也能浏览**。离线目录保留当前方案浏览过的记录，支持多词过滤、版本和来源时间。已安装、心愿单和固定搜索不会随清除缓存消失。返回目录时恢复当前搜索、筛选与对比。
- **批量处理可中断**。在“我的服务”勾选多个服务，选择“诊断所选”或“应用到客户端”。批量操作会逐项显示结果。可跳过排队项，也可仅重试失败项。
- **缩小操作范围**。助手识别否定、条件和多步骤表达。点名的诊断会限制检查范围。预览快照之后的服务变更会阻止旧确认，切换主题不影响服务核对。
- **隐私与可读性**。检查跨方案的受保护值，防止误贴到目录或模型请求。已连接工具的快速查找只读取本机最近一次检查得到的名称。改善两套主题的文字对比度，空闲时减少状态读取。

升级前请导出方案，保留旧安装器，从托盘完全退出并关闭引用 Harbor 的客户端。原地升级沿用原账户、路径和系统凭据。旧版共用目录缓存不会归入任何新方案。重新搜索可创建独立缓存。换电脑请使用迁移文件并补填凭据。

## English

**Open a connected tool by name.** Start the bundled Harbor Toolbox, press **Ctrl K** or **⌘ K**, type `text stats` and press Enter. Inspect the selected tool in Playground before approving any call.

- **Offline discovery.** Filter recently viewed Registry listings by name, description, version and format. Each profile has its own cache. Verify the record online before setup. Resume your filters and comparisons after navigating away.
- **Batch results.** Send a selection to Doctor or Clients. See individual results, skip queued operations and retry only the entries that failed.
- **Scope and recovery.** Review conditional or conflicting instructions in Ask Harbor. A targeted diagnosis stays within the selected servers. Server changes after a snapshot preview invalidate that approval. A theme change does not.
- **Privacy and accessibility.** Check for protected values before search and model egress. Search tool names from the last successful inspection without waking servers. Read clearer secondary text in both themes and reduce idle polling.

Export your profile and keep the previous installer. Quit from the tray and close dependent clients before upgrading in place. Retain the OS account, credential store and installation path. Revisit the Registry to populate the new per-profile cache. For a new computer use a migration file and rebind secrets.

## Verification boundaries · 验证边界

Windows installers have no publisher signature. macOS bundles are ad hoc signed and unnotarized. Claude Desktop retained a signed-out configuration, with MCP handshake and tool discovery still pending. Assistant tests covered offline commands and HTTP contracts. No live model inference or third-party MCP installation was performed. Use the [test matrix](TESTING.md) for specific platform and client results.

Windows 版无发行者签名。macOS 版仅本地签名，未公证。Claude Desktop 免登录测试覆盖配置保留，协议握手和工具发现仍待验证。助手完成离线指令和 HTTP 接口测试。未进行真实模型推理或第三方 MCP 安装。
