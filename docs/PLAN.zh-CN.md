# 实施计划与技术验证

首轮核查于 2027-01-01。2027-01-02 更新至 1.2.0。需求由两段合并，迁移须在目标机重建可执行环境，默认排除敏感信息。交付范围包含本地构建、测试、打包和 GitHub 准备。没有获得确认前不公开发布、不启用收费服务、不改动机器级设置。

## 技术选型记录

- [MCP 版本页](https://modelcontextprotocol.io/docs/2026-07-28/learn/versioning) 将 `2026-07-28` 列为当前版本。[变更表](https://modelcontextprotocol.io/specification/2026-07-28/changelog) 和 [HTTP 绑定](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http) 改用无会话核心、按请求携带版本和能力，`server/discover` 用于发现，旧版才要求 `initialize`。不要把“未运行旧握手”判为故障。用[官方 Go SDK](https://github.com/modelcontextprotocol/go-sdk#protocol-version-compatibility) v1.9.1 的默认协商与显式旧版传输。健康检查报告实际协商的版本。是否支持某个协议版本与是否实现全部可选扩展是两件事。
- [Tauri 2 官方 Windows 前置条件](https://v2.tauri.app/start/prerequisites/) 包含 Microsoft C++ Build Tools 和 WebView2。本机为 Windows 10 Pro 19045 x64，已有 WebView2，缺少 Rust、MSVC 和 Windows SDK。为避免系统级安装改用 [Wails 3](https://wails.io/) 的[稳定版本 3.2.0](https://github.com/wailsapp/wails/releases/tag/v3.2.0)，复用系统 WebView。Go 1.27.5 经官方 SHA-256 校验后在工作区解压。Wails、官方 MCP SDK、系统凭据库、SQLite 及进程采集依赖已在此环境通过 Go 编译探测。
- React、TypeScript、Tailwind、Vite 编译后嵌入程序。发行包不附带 Node、Go、Rust 或 Chromium。只有用户选择安装的第三方服务可能需要额外运行时。Windows 采用用户级 NSIS 和便携程序，macOS、Linux 各用原生 CI 构建。系统密钥通过[操作系统凭据库](https://github.com/zalando/go-keyring) 保护。桌面与服务共用一个可执行程序，不在生产环境开管理监听端口。
- 官方 [Registry API](https://github.com/modelcontextprotocol/registry/blob/main/docs/reference/api/official-registry-api.md) 的 `/v0.1/servers?version=latest` 在目标网络返回有效服务器描述。目录仍是预览版，后端按不可信输入处理。应用主动联网须由用户单独触发。

## 可检查任务

| 顺序 | 里程碑 | 通过条件 |
|---|---|---|
| 0 | 调研、路径与构建验证 | 14 项对照及反馈、协议和依赖验证可复核 |
| 1 | v0.1 本地可用 | 创建本地与远程条目，真实启动、连接、关闭、日志。至少两个客户端保留原文，拒绝冲突并可恢复 |
| 2 | v0.2 发现和分发 | 可查询真实目录，展示实际命令，用户确认后执行。多客户端变更冲突保护与加密备份 |
| 3 | v0.3 诊断和迁移 | 工具、资源、提示词、参数校验与明确授权，运行指标，已验证版本回滚，迁移时重新绑定凭据 |
| 4 | 发行候选验证 | 双语、双主题、托盘、快捷键、界面回归、真实截图与操作演示、安装与卸载、核心覆盖率至少 80% |
| 5 | v1.0.0 私有交付 | 本地工具库、分方案心愿单、下载与更新、安装取消、跨系统配置恢复、三系统原生安装验证、客户端改写保护 |
| 6 | v1.1.0 公开准备 | 中英文自然语言助手、商店筛选与比较、离线和接口测试、仓库历史与依赖安全审查、三系统原生回归 |
| 7 | v1.2.0 工具库与操作范围 | 分方案离线目录、跨服务工具查找、批量失败重试、按选择范围诊断与同步、快照变更检查、重复验证 |
| 7 | 后续验证 | 核对品牌、签名和公证，补测其余系统、长期稳定性、真实模型与需登录的客户端场景 |

## 验证方法

1. 核心 Go 测试使用临时文件、临时密钥、真实子进程和回环网络。协议对端使用官方 SDK，覆盖当前与兼容路径。所有配置断言使用隔离的用户目录。
2. 用实际数据库与开发测试桥运行端到端测试。生产版只暴露原生绑定。用独立用户数据检查桌面窗口、系统凭据和安装程序。区分 Windows 10 本机验证、托管系统运行结果与尚未执行的场景。详见[测试报告](TESTING.md)。
3. 将项目范围、限制、证据、复现命令和校验和随包交付。源码和安装包分别放在 main 和 v1.2-builds 分支。公开前核对仓库历史、构建记录、用户授权与[安全审查范围](SECURITY-REVIEW.md)。
