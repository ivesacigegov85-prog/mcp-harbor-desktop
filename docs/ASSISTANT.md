# Harbor AI 助手 · Assistant

[使用手册](USER_GUIDE.zh-CN.md) · [Quick start](../README.md) · [Data handling](../SECURITY.md)

## 中文

按 **Ctrl I** 或 **⌘ I**，也可以点顶栏的星光图标。每次打开都从离线指令开始。选择例句只会填入输入框。按 Enter 生成建议，再核对具体目标和操作。每条建议只处理一个任务。当前窗口暂存最近六轮问题及建议，关闭后清空。

| 你可以说 | 下一步 |
| --- | --- |
| 哪些服务正在运行？ | 查看本机记录的服务状态、工具数量和最近错误 |
| 我想读取 PDF、整理文件、搜索网页 | 选择推荐的检索词，再点“在官方目录搜索”。只发送选中的关键词 |
| 帮我安装 Playwright | 查看目录和包源，检查依赖，审核版本、路径、命令和权限后决定是否安装 |
| 启动 Harbor Toolbox | 核对目标并点击启动。接着可以输入“停止它” |
| 统计字数：你好 Harbor | 审核内置工具名和原文，确认后返回 9 个字符、13 个 UTF-8 字节 |
| 现在上海几点？ | 核对 Asia/Shanghai 时区并调用内置时钟。也可直接指定 IANA 时区。未识别的地名会显示 UTC，请先核对 |
| 格式化 JSON：{"a":1} | 预览本地格式化工具的参数，确认后查看结果 |
| 把 Harbor Toolbox 同步到 Codex 和 Cursor | 核对预选的客户端和服务，预览差异，选择备份并应用 |
| 为什么服务启动不了？ | 查看已知问题，选择运行 MCP Doctor。外部服务可能需要额外启动确认 |
| 检查更新、查看心愿单、准备换电脑、撤销客户端更改 | 每次输入一项，进入更新、心愿单、迁移预览或备份列表 |

助手不会自动把请求当作终端命令。未找到唯一目标时需要选择。自然语言调用限于内置时间、文本统计、JSON 格式化和 URL 编码。第三方工具仍在调试工作台选择，审核参数后调用。助手中的“回滚”恢复曾经验证成功的启动配置，客户端文件请在“备份与恢复”中处理。

### 指令范围

- “打开离线目录”只查当前方案的缓存。“有哪些无需安装的工具”打开内置服务。
- “把 Harbor Toolbox 同步到 VS Code”默认选中 VS Code 的 Copilot 适配器。仅在明确说“VS Code 本地”时选择旧版适配器。应用前仍会显示差异。
- “诊断 World Clock”匹配到此服务时只检查它。请查看建议中列出的服务。没有匹配项时，诊断入口会显示整个方案。
- 否定、条件、多个动作和删除指令会触发额外保护。表达复杂时请拆成多句。文本统计等指令把冒号之后的内容视为数据。助手不能保证识别所有歧义，请核对每次确认。

### 可选模型

- **离线指令** 使用内置中英文匹配规则，适合上表中的任务。无需下载模型。联网查询、连接远程服务等操作仍需要网络。
- **Ollama** 需要你已有的本地服务。选择 Ollama 并填写已安装的模型标识。Harbor 仅请求本机 127.0.0.1:11434 的 /api/chat，不下载模型。请核对 Ollama 的[离线设置](https://docs.ollama.com/faq#how-can-i-disable-ollamas-cloud-features)及所选模型。明确标为 cloud 的名称会被拒绝。
- **OpenAI** 需要你自己的 API 账户。填入支持结构化输出的 Chat Completions 模型名称和密钥。点“加密保存”后，密钥保存在当前方案的本机加密数据库中，可在同一处移除。不要把密钥粘贴到对话里。发送前会展示本次内容和目的地，可能按供应商政策收费。

模型每次只接收本轮文字、固定指令和建议格式。历史轮次、工具响应、日志、配置和本地服务清单不会作为上下文附加。你自己输入的路径、名称和其他资料仍在文本中。模型建议可能有误。云端请求设置 store 为 false，服务方的处理与留存规则仍然适用。当前验证覆盖离线流程和接口契约，未运行真实模型推理。

## English

Open the sparkles button or press **Ctrl I** / **⌘ I**. The assistant starts in offline command mode every time. Examples fill the composer. Enter proposes one action for review. The last six prompts and suggestions are held in memory while the panel is open.

| Example | Review step |
| --- | --- |
| Which servers are running? | See local session status and last known errors |
| Find tools for PDFs, folders and web search | Pick a keyword and choose Search Registry. Only that search term goes to the Registry |
| Install Playwright | Review the publisher, package, prerequisites, commands and permissions in Discover |
| Start Harbor Toolbox | Choose the proposed server and start it. Follow up with “Stop it” |
| Count words: Hello Harbor | Confirm the input and see the result from the bundled server |
| What time is it in Asia/Tokyo? | Check the proposed IANA zone before calling the clock. Unknown city names can fall back to UTC |
| Sync Harbor Toolbox to Codex and Cursor | Review the selections and diff before applying with backups |
| Why won’t my server start? | Inspect known errors or run MCP Doctor |
| Check updates / Show wishlist / Export profile / Undo client changes | Ask for one at a time. Verify the target before continuing |

Use “Show cached tools” to browse the current profile offline, or “Show built-in tools” to see bundled services. “Sync Harbor Toolbox to VS Code” selects the Copilot adapter. Say “VS Code Local” for the legacy format. Doctor scopes its checks to matched servers. If there is no match, review the full profile shown before starting diagnostics.

The planner checks for negation, conditional requests, conflicting actions and removals. Give it one task at a time. Text after the delimiter in a text utility request is literal payload. Review the selected action, target and scope even when the wording seems unambiguous.

The assistant can propose four built-in calls for time, text statistics, JSON formatting and URL encoding. Use Playground for third-party tools. Natural language is never interpreted as shell code. Server rollback and client-file recovery are separate workflows.

**Offline commands** use bilingual rules without a model. **Ollama** requires a running service and an installed model. Harbor sends [structured chat requests](https://docs.ollama.com/capabilities/structured-outputs) only to the loopback endpoint on port 11434. Check the server’s own network settings. **OpenAI** requires your own key and a Chat Completions model supporting [Structured Outputs](https://developers.openai.com/api/docs/guides/structured-outputs). Save or remove the encrypted key within the selected profile. Never put a credential in chat.

Each model message requires approval. Only your current text, a fixed instruction and the output schema are included. No prior messages, local inventory, logs or tool output are appended. Review your own message for sensitive content. API charges and provider data handling policies may apply even with storage disabled in the request. Model suggestions can be wrong. This version was tested offline and at the HTTP contract level. Live inference remains unverified.
