# MCP Harbor Desktop 1.1.0

[Download · 下载](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/tree/v1.1-builds) · [Checksums · 校验和](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/blob/v1.1-builds/SHA256SUMS.txt) · [Install · 安装](INSTALL.md) · [Verification · 实测](TESTING-1.1.0.md) · [Security · 安全](SECURITY-REVIEW-1.1.0.md)

## 中文

**用一句话找到工具，核对后在本机执行。** 打开后按 **Ctrl I** 或 **⌘ I**，输入“统计字数：你好 Harbor”。核对内置工具和文字，确认后查看字符数和字节数。整个流程不需要账号或模型。

- **自然语言助手**。用中文或英文查看服务状态、定位故障、生成商店查询、选择同步目标，或调用内置时间、字数、JSON 和 URL 工具。默认用离线规则。可选的 Ollama 和 OpenAI 接口每次发送前都要确认。详见[助手指南](ASSISTANT.md)。
- **商店**。按任务、运行时和连接方式筛选。并排比较最多三个真实目录条目，查看来源与版本。在当前方案中主动保存常用搜索。打开安装向导后仍需审核来源、命令和权限。
- **隐私和恢复**。过滤目录默认值和敏感回显。密钥按方案分开，聊天记录不会随方案迁移。快速连续切换语言和主题时，两项设置都能保存。
- **从 1.0.0 升级**。建议先导出方案并保留旧安装程序。退出托盘，关闭使用 Harbor 的客户端，沿用原位置安装。系统凭据应留在原用户账户中。导出文件不会带走受保护的变量值或模型密钥。更换机器须重新绑定凭据和检查路径。

**验证边界**。助手验证覆盖离线功能和接口契约，未调用真实模型。未安装第三方 MCP。Claude Desktop 免登录只验证启动与配置保留，握手和工具发现待验证。Windows 安装包没有可信发行者签名，macOS 采用本地签名，尚未公证。请遵守设备安全策略。

## English

**Find a tool in plain language and review the action before running it.** Press **Ctrl I** or **⌘ I** and type “Count words: Hello Harbor”. Check the selected Toolbox action and confirm. The bundled server returns character and byte counts, with no account or model required.

- **Ask Harbor** in English or Chinese about service status, diagnostics, store searches and client selection. Check the time, count text, format JSON or encode a URL with local tools. Offline rules are the default. Optional Ollama and OpenAI requests require separate approval for each message. See the [assistant guide](ASSISTANT.md).
- **Discover** tools by task, runtime or connection type. Compare up to three actual listings side by side. Save frequent searches in one profile. Review sources, commands and permissions before installation.
- **Privacy and reliability** improvements filter sensitive metadata and publisher defaults. Each profile has its own encrypted model key. Chat history is excluded from migration. Rapid language and theme edits survive a restart.
- **Upgrading from 1.0.0**. Export a profile and keep your prior installer. Quit from the tray, close client applications using Harbor and install at the existing location. Retain the operating system credential. When moving to another machine, recheck paths and rebind secrets. The export omits protected values and model keys.

**Known limits**. Assistant testing covered offline actions and the HTTP contract. Model inference and third-party MCP installations were excluded. Claude Desktop retained the signed-out entry. Its protocol handshake and tool discovery are still pending. Windows packages have no publisher signature. macOS builds use ad hoc signing without notarization. Respect the security policy of your device.
