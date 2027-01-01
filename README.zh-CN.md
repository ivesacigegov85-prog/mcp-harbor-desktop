<p align="center"><img alt="MCP Harbor Desktop 帆船标志" src="assets/harbor.svg" width="80"></p>

<h1 align="center">MCP Harbor Desktop</h1>

<p align="center"><strong>一个地方，管理你的所有 MCP 服务。</strong></p>

<p align="center">
  <a href="README.md">English</a> ·
  <a href="docs/INSTALL.md">下载与安装</a> ·
  <a href="docs/USER_GUIDE.zh-CN.md">中文使用手册</a> ·
  <a href="docs/TESTING.md">测试报告</a> ·
  <a href="CONTRIBUTING.md">参与贡献</a>
</p>

把常用的 AI 扩展放在自己的工具库里。从官方 MCP 目录查找服务，加入心愿单，确认后安装，分发到多个客户端。更换电脑时，可以带走配置和心愿单。核心功能免费，采用 [MIT 许可证](LICENSE)。本地管理无需注册 Harbor 账户，也无需中心服务器。

**1.2.0 · [下载 Windows、macOS 或 Linux 版](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/releases/tag/v1.2.0)** · [安装与校验](docs/INSTALL.md) · [验证范围](docs/TESTING.md)

[备用下载](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/tree/v1.2-builds) 提供安装包、源码和校验文件。Windows 版尚无发行者签名，macOS 版只有本地签名，未公证。项目独立开发，与已有的 [MCP Harbor 目录](https://mcpharbor.app/) 无隶属关系。

![中文概览界面，显示三个内置服务、两个运行中的本地进程和实际资源采样](docs/media/overview-zh.png)

截图来自独立测试方案，展示了三个真实内置服务。首次打开只有处于停止状态的 Harbor Toolbox。

## 只记得工具名，也能直接找到它

先启动 **Harbor Toolbox**，按 **Ctrl K** 或 **⌘ K**，输入 `text stats` 并回车。工作台会打开 `text_stats` 的参数结构。核对内容后再确认调用。搜索只读取已连接服务的工具名称，不会启动其他服务。

![在已连接的服务里查找工具](docs/media/tool-search.png)

**[1.2.0 新功能](docs/RELEASE-1.2.0.md)**

- **发现 → 离线目录** 可以按名称、描述、格式和版本筛选最近浏览过的目录记录。工作和个人方案分别保存。准备安装时点“联网核对”。
- **我的服务** 可以只对选中的服务运行诊断或应用到客户端。批量操作支持跳过排队项、只重试失败项。恢复快照时，如果预览后服务配置发生了变化，Harbor 会请你重新核对。
- **AI 助手** 支持“打开离线目录”“把 Harbor Toolbox 同步到 VS Code”等指令。遇到互相冲突的动作会请你分步说明。搜索和模型请求发送前会检查已保存的受保护值。

<details>
<summary>查看离线检索和部分启动失败时的操作界面</summary>

![在本机检索真实目录缓存](docs/media/offline-catalog.png)

下图在隔离方案中故意填写了一个不存在的程序路径。两项内置服务已启动，可单独重试失败的那一项。

![批量启动结果与单独重试](docs/media/batch-report.png)

</details>

## 用一句话开始

按 **Ctrl I** 或 **⌘ I**，输入“统计字数：你好 Harbor”，核对参数并确认，内置服务会返回真实结果。输入“帮我找能读 PDF 的工具”，核对关键词后可搜索官方目录。离线模式使用内置规则。可选 Ollama 与 OpenAI 接口需逐次确认，真实模型推理尚未验证。详见[助手使用指南](docs/ASSISTANT.md)和[安全审查](docs/SECURITY-REVIEW.md)。

![助手在本机启动 Toolbox 并调用文本统计](docs/media/assistant-call.png)

## 下载与安装

| 系统 | 下载形式 | 运行条件 |
| --- | --- | --- |
| Windows x64、ARM64 | [当前用户安装包或便携 ZIP](docs/INSTALL.md#windows) | Microsoft WebView2 |
| macOS Apple 芯片、Intel | [DMG 磁盘映像](docs/INSTALL.md#macos) | 已在 macOS 15 验证，注意系统签名策略 |
| Linux x64、ARM64 | [Debian 安装包或 tar.gz](docs/INSTALL.md#linux) | GTK 4、WebKitGTK 6、已解锁的 Secret Service |

主程序和内置工具无需 Go、Node.js 或 Python。另见[源码构建](docs/DEVELOPMENT.md)和[已验证的具体系统版本](docs/TESTING.md)。

首次启动不安装第三方服务。你选用的外部服务可能需要额外运行时、账户、权限或付费 API。

## 先在本机完成一次调用

1. 在 **概览** 找到 **Harbor Toolbox**，点右侧三角按钮，等状态变为“运行中”。
2. 进入 **调试工作台**，选择 **text_stats**，输入 `{"text":"你好，Harbor"}`。点“调用工具”，检查目标和参数后确认。结果会显示字符数、字节数等。
3. 打开 **诊断**，运行 **MCP Doctor**，查看协议、工具数量、运行时和客户端配置。检查已停止的服务时会临时建立连接，诊断结束后关闭。诊断不调用工具。
4. 打开 **客户端**，选择服务和目标客户端。先关闭目标程序，再“预览更改”，核对路径与新增内容后“备份并应用”。重新加载客户端即可。撤销时打开“备份与恢复”。如果客户端已改写文件，可以预览只撤销 Harbor 新增的条目。
5. 想尝试远程服务，可以在 **发现** 中打开 [OpenAI Docs](https://developers.openai.com/learn/docs-mcp) 模板。安装本地软件包时，请先查看来源、版本、实际命令、影响目录和权限。

<details open>
<summary><strong>实际操作演示</strong> · 启动、发现、调试、确认、诊断与主题切换</summary>

![真实软件操作演示，展示内置服务启动、工具请求与返回结果、诊断及双语切换](docs/media/walkthrough.gif)

使用真实程序界面和隔离的本地后端采集关键帧，省略了操作间的等待。开发环境可使用 `pnpm demo` 重录。

</details>

<details>
<summary>发现中心、窄窗口、深色主题与诊断报告</summary>

![对比真实目录中的工具版本、依赖和远程主机](docs/media/compare.png)

![官方目录、快捷搜索和离线工具](docs/media/discover.png)
![760 像素的深色窗口](docs/media/discover-compact.png)

![英文深色概览](docs/media/dark.png)
![中文版诊断页](docs/media/doctor.png)

</details>

## 功能

| 模块 | 可以做什么 |
| --- | --- |
| AI 助手 | 用中英文提出任务，预览本地调用、选择目标客户端、检查服务或迁移方案。模型只能给出建议 |
| 工具商店 | 按任务浏览，按运行环境和入库状态筛选，保存常用搜索，同时对比最多三项真实目录记录 |
| 我的服务 | 添加本地命令或远程 URL，启动、停止、重启、批量处理、分组、收藏和打标签。查看状态、运行时长、延迟、错误次数及可采集的 CPU 和内存数据 |
| 发现中心 | 主动搜索[官方 Registry](https://modelcontextprotocol.io/registry/about)，按分类过滤，查看仓库、包、版本、运行条件和许可证。热门页按明确样本的真实 GitHub 星标排序，未提供的数据标记缺失 |
| 安装与更新 | 核对依赖、版本、系统限制、来源和命令后安装固定版本的 npm、PyPI 包或带标签的 Docker 镜像。可添加 npx、Python、uv、uvx 等已有命令 |
| 下载与更新 | 按 Ctrl J 查看本次安装、取消进行中的任务、检查更新或恢复迁移来的安装。每套方案有独立心愿单 |
| MCP Doctor | 检查启动条件、必填变量、连接、协议和实际能力，提供中英修复提示及去敏报告 |
| Universal MCP Profile | 将多个服务配置到多个兼容客户端。预览新增项，写前自动备份，同名冲突和外部修改会阻止覆盖 |
| MCP Migration | 迁移方案和心愿单时排除受保护字段的值。目标设备创建新方案，检查路径、补齐运行环境、重新安装托管包、绑定敏感字段 |
| 回滚与快照 | 恢复最近通过协议校验的服务配置，比较和恢复方案快照，或单独恢复客户端文件 |
| 调试与日志 | 查看工具、资源、提示词和参数结构，校验 JSON，确认后调用。检索事件和调用历史，不把原始参数和结果写入历史 |

### 与常用工具的分工

| 目标 | [官方 Registry](https://modelcontextprotocol.io/registry/about) | [MCP Inspector](https://github.com/modelcontextprotocol/inspector) | Harbor Desktop |
| --- | --- | --- | --- |
| 查找公开服务 | 查询目录元数据 | 连接选定目标 | 搜索、查看包信息和运行条件 |
| 验证协议 | 提供发布信息 | 交互式协议调试 | 实时能力、工作台与健康检查 |
| 管理多个客户端 | 由下游实现 | 无此核心流程 | 一次预览、备份分发、按文件恢复 |
| 换电脑 | 提供服务标识 | 在新环境重新连接 | 导出、迁移检查和重装引导 |

[完整调研](docs/RESEARCH.zh-CN.md)覆盖 14 个项目和客户端，列有官方资料、用户问题、命名风险及四项差异化功能的选择依据。

## 客户端兼容表

| 配置目标 | 格式 | stdio | HTTP | 旧版 SSE | 真实客户端免登录验证 |
| --- | --- | :---: | :---: | :---: | --- |
| OpenAI Codex | TOML | ✓ | ✓ | — | CLI 成功发现工具和资源 |
| Claude Desktop | JSON | ✓ | — | — | Windows 应用保留配置，**握手待验证** |
| Claude Code | JSON | ✓ | ✓ | ✓ | CLI 三种传输均获取工具列表 |
| Cursor | JSON | ✓ | ✓ | ✓ | Cursor Agent 列举工具、资源和提示词 |
| VS Code · Copilot | JSON | ✓ | ✓ | ✓ | Copilot CLI 列出并读取用户配置 |
| VS Code · Local | JSONC | ✓ | ✓ | 自动协商 | 编辑器 CLI 改写文件后保留配置 |
| Gemini CLI | JSON | ✓ | ✓ | ✓ | 三种传输均完成初始化和 ping |

勾选表示支持生成配置。HTTP 指 Streamable HTTP。VS Code Local 用 HTTP 配置协商旧服务，请根据实际使用的模式选择目标。带受保护请求头的远程服务只在 Harbor 中使用。详见[路径与限制](docs/ADAPTERS.md)和[实测版本与结果](docs/TESTING.md)。没有测试登录后的 AI 对话。

## 本地运行与隐私

主程序使用 Go、Wails 3、[官方 MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk)、React、TypeScript、Tailwind 和 SQLite。支持协商 [MCP 2026-07-28](https://modelcontextprotocol.io/docs/2026-07-28/learn/versioning) 及兼容旧会话。桌面程序不开放管理服务端口。数据库中的配置、日志和备份经过加密，主密钥由系统凭据库保管。

第三方命令拥有当前用户的权限。敏感值只应放在受保护字段，避免写入名称、参数、路径、URL 或截图。连接中的远程服务会定期查询能力。更多边界见[安全说明](SECURITY.md)。

## 常见问题

**运行环境显示未安装，必须全部装齐吗？** 只需要当前服务依赖的程序。内置工具可以离线使用。

**为什么不能同步？** 检查同名冲突、配置文件格式、待核对的迁移项、目标传输方式和远程请求头。如果文件在预览后被其他应用修改，请先检查外部改动，再重新预览。

**停止服务会关掉其他客户端的副本吗？** Harbor 只管理自己建立的会话。其他客户端可能独立启动进程。停止远程连接不会关闭远端主机。

**更新失败怎么办？** 托管包安装失败时保留原配置。新版本运行异常时，在服务菜单中选择“一键回滚”，前提是存在此前成功连接的版本。客户端文件可单独恢复，方案快照不包含已删除的软件包文件。

**有哪些快捷键？** Ctrl I 打开助手，Ctrl J 打开下载与更新，Ctrl K 搜索，Ctrl N 添加，Ctrl 1–8 切换页面，Ctrl 加逗号打开设置，Esc 关闭对话框。macOS 使用 Command 键。

## 参与项目

[贡献指南](CONTRIBUTING.md) · [行为准则](CODE_OF_CONDUCT.md) · [开发文档](docs/DEVELOPMENT.md) · [客户端适配](docs/ADAPTERS.md) · [插件扩展](docs/EXTENSIONS.md) · [品牌设计](docs/BRAND.md) · [路线图](ROADMAP.md) · [更新记录](CHANGELOG.md) · [发布检查](docs/RELEASE.md)

欢迎提交中文或英文反馈、测试、适配器、模板、翻译和数据源。请注明实测平台、客户端版本，并删除所有个人路径与敏感信息。
