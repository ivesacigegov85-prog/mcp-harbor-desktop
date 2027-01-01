# MCP Harbor Desktop 调研与取舍

调研日期为 2027-01-01。样本包括 8 个目录、调试器或管理器和 6 个目标客户端。依据是上游文档、源码说明、发行记录和公开问题。表里的上手成本按首次可用所需步骤分为低（浏览或现成界面）、中（装客户端、配置运行时或文件）、高（额外部署或容器）。这是任务分析，没有进行用户计时或市场份额调查。没有证据的能力标为未核实。开源许可指相应代码，不能外推到托管服务、二进制分发或第三方插件。

## 命名风险

- [MCP Harbor](https://mcpharbor.app/) 已有同名目录和[远程搜索端点](https://mcpharbor.app/mcp/)，还有独立的 [mcp-harbor-search 仓库](https://github.com/punkjazz-labs/mcp-harbor-search)。[另一种 Harbor MCP](https://www.oreonit.com/harbor-mcp/latest/DESIGN/) 面向容器制品仓库。仅用两词容易让用户误认关系。
- 暂用 **MCP Harbor Desktop**，仓库建议 `mcp-harbor-desktop`。品牌副标题明确是本地桌面管理器。与前述产品无隶属关系，不借用标志、认证和流量。公开发行前仍需确认最终名称和商标，检索不能证明商标可用。

## 竞品矩阵

平台缩写 W、M、L 分别指 Windows、macOS 和 Linux。浏览器页面的跨端可用性与本地执行支持分开看待。

| 项目及一手资料 | 上手 / 平台 | 兼容与同步方式 | 发现、安装与诊断 | 权限与许可 |
|---|---|---|---|---|
| [官方 Registry](https://modelcontextprotocol.io/registry/about) | 低，Web/API | 下游按格式消费元数据，无本地配置写入 | 名称、版本、包和远程端点。仍处于预览期，不托管软件包，不为可运行性背书 | 发布者命名空间验证。[新代码 Apache-2.0、部分原 MIT、文档 CC BY 4.0](https://github.com/modelcontextprotocol/registry#license) |
| [官方 Inspector](https://github.com/modelcontextprotocol/inspector) | 中，Node / 浏览器 / CLI | 连接单个目标并做协议测试 | Tools、Resources、Prompts、请求及鉴权调试。适合复现，不承担多客户端事务 | 代理鉴权、可用时使用系统密钥环。[许可处于 MIT 向 Apache-2.0 迁移中](https://github.com/modelcontextprotocol/inspector#license) |
| [Smithery](https://www.smithery.ai/future) | 低，Web | 已并入 Arcade，原代理和托管身份于 2026-10-31 关闭 | 继续提供目录。不能把旧教程中的托管连接当作当前可用能力 | 原授权须迁移，网站开放源代码许可未核实 |
| [Glama](https://glama.ai/mcp/methodology) | 浏览低，托管中，Web | 可通过 [Router](https://glama.ai/mcp/gateway) 汇聚服务 | 自动构建、检查元数据、评估及[在线 Inspector](https://glama.ai/mcp/inspector) | [托管凭据和按工具授权](https://glama.ai/mcp/faq)，平台开源许可未核实，评分不能代表本机兼容性 |
| [Docker MCP Toolkit](https://docs.docker.com/ai/mcp-catalog-and-toolkit/toolkit/) | 高，Docker Desktop W/M/L 或 CLI | [Profile](https://docs.docker.com/ai/mcp-catalog-and-toolkit/profiles/) 通过 Gateway 服务多个客户端 | Catalog 与容器运行环境，支持列出工具、排查网关问题 | 容器边界、授权、可核验签名。[Gateway MIT](https://github.com/docker/mcp-gateway)，Desktop 另有条款 |
| [MCP Manager](https://github.com/xjeway/mcp-manager) | 低至中，桌面 W/M/L | 多客户端导入、按客户端启用、备份和回滚 | 可接官方与 GitHub Registry，编辑草案、检查配置 | 直接读写本地文件，作者提示仍需检查改动。MIT |
| [mTarsier](https://github.com/mcp360/mTarsier) | 低至中，桌面 W/M/L | 本地统一管理多个 AI 工具和 Skills | 市场、深链与安装引导，详见[发行记录](https://github.com/mcp360/mTarsier/releases)。端到端健康检查范围未核实 | 本地配置权限，MIT |
| [CC Switch](https://github.com/farion1231/cc-switch) | 中，桌面 W/M/L | [跨应用管理 MCP 与导入](https://github.com/farion1231/cc-switch/blob/main/docs/user-manual/zh/3-extensions/3.1-mcp.md)，另含供应商切换 | 偏向集成配置、代理和备份，协议级调试未核实 | 需要目标配置的本地权限，MIT |
| [OpenAI Codex](https://developers.openai.com/codex/mcp) | 中，CLI / IDE / 桌面 | TOML 用户或项目范围，stdio、Streamable HTTP，CLI 与扩展可共用 | 命令行管理与状态，环境变量和超时设置 | 工具允许/禁用、OAuth 和环境变量引用。[CLI Apache-2.0](https://github.com/openai/codex/blob/main/LICENSE) |
| [Claude Desktop](https://support.claude.com/en/articles/10949351-getting-started-with-local-mcp-servers-on-claude-desktop) | 低，图形扩展，文件配置中 | [本地 JSON](https://modelcontextprotocol.io/docs/2026-07-28/develop/connect-local-servers)，远程连接器另行配置 | 扩展目录、开发者日志和重启排错 | 用户批准安装，组织可限制扩展。商业客户端，Linux 文件路径不等同于官方桌面发行承诺 |
| [Claude Code](https://code.claude.com/docs/en/mcp) | 中，CLI W/M/L | 本地、项目或用户范围，HTTP、stdio、旧 SSE，支持团队项目文件 | `/mcp`、状态和 OAuth，远程须写类型 | 项目信任和组织策略。按产品条款使用，不推断为开源 |
| [Cursor](https://cursor.com/docs/context/mcp) | 中，编辑器 W/M/L | 全局或项目 `mcp.json`，stdio 与 URL，托管代理范围不同 | 设置、工具、输出日志，环境变量插值依版本而异 | 人工授权和 OAuth，商业产品。原文档目前跳转至 Grok Build 文档，仍列出 Cursor 路径 |
| [VS Code](https://code.visualstudio.com/docs/agents/reference/mcp-configuration) | 低至中，编辑器 W/M/L | Copilot 原生用户文件或工作区配置，老 Local 格式另存 | 引导配置、工具选择、信任和日志。旧 Local 路线有退役时间表 | 按工作区与工具授权。[Code - OSS MIT](https://github.com/microsoft/vscode)，微软分发版和 Copilot 另计 |
| [Gemini CLI](https://geminicli.com/docs/tools/mcp-server/) | 中，CLI W/M/L | `settings.json` 的 `mcpServers`，区分 `url` 和 `httpUrl` | 会话发现、`/mcp` 状态、工具控制和 OAuth | `trust`、工具过滤，默认不代替用户授予信任。[Apache-2.0](https://github.com/google-gemini/gemini-cli/blob/main/LICENSE) |

## 真实反馈怎样改变设计

问题单代表报告者遇到过的情形，可能已修复，不代表当前版本一定有缺陷。没有把厂商自述、点赞、搜索排序或未核实的评论转成产品评分。

| 可复核样本 | 对产品的影响 |
|---|---|
| [Registry #1676](https://github.com/modelcontextprotocol/registry/issues/1676) 报告同名旧版本排在前面。[Registry #1107](https://github.com/modelcontextprotocol/registry/issues/1107) 反映不同目录收录不同步 | 明确来源、读最新标识、显示获取失败，不以首条记录推测最新版 |
| [Inspector #831](https://github.com/modelcontextprotocol/inspector/issues/831) 的 Windows / FastMCP 连接问题和 [Codex #20883](https://github.com/openai/codex/issues/20883) 的多会话进程成本 | 分开呈现运行时、路径、传输与协议，区分本应用和其他客户端启动的进程，限制监控数据范围 |
| [Claude Code #110657](https://github.com/anthropics/claude-code/issues/110657) 的配置不可读与覆盖报告，以及 [CC Switch #6377](https://github.com/farion1231/cc-switch/issues/6377) 的旧配置回写报告 | 文件不可读或损坏即中止。预览后核对版本，拒绝用旧备份覆盖后续修改 |
| [Cursor 论坛](https://forum.cursor.com/t/config-interpolation-env-name-not-working-in-headers-for-remote-mcp-servers/156069) 反映远程请求头插值失败，[Gemini #6639](https://github.com/google-gemini/gemini-cli/issues/6639) 和 [Smithery OAuth 报告](https://github.com/anthropics/claude-code/issues/37657) 涉及 401 与回调 | 不向客户端复制令牌，不把无法转换的客户端标成同步成功。明确区分鉴权失败和网络故障 |
| [VS Code #340179](https://github.com/microsoft/vscode/issues/340179) 记录迁移兼容验证，[多客户端使用者的迁移经历](https://www.reddit.com/r/mcp/comments/1rt5sky/) 提到重复维护配置 | 新旧文件各有目标项。展示实际路径，避免双写，按服务、按客户端预览和恢复 |

## 四个可验收的差异化流程

1. **MCP Doctor** 将环境、配置、协议、版本与能力清单串成一次可复测的诊断。面向用户提供中英修复步骤，面向维护者提供去敏报告。
2. **Universal MCP Profile** 在执行以前说明每个目标的新增内容和不兼容原因。对同名冲突、文件漂移和写入中断做保护。用户无需了解 TOML 与 JSON 的差异。
3. **MCP Migration** 把配置与凭据拆开。目标机器先检查路径、运行时、缺失变量，用户检查后才会执行。备份不冒充跨设备可用的凭据仓库。
4. **已验证配置回滚** 记录真正通过连接和能力检查的配置，区别于刚刚保存的配置。发生升级失败时允许安全返回，客户端文件恢复单独记录。

这些流程的价值是把安装、验证、分发和撤销连接起来。部分组件在其他工具中已有先例，不宣称独家首创。
