# Release security review · 发布安全复核

**MCP Harbor Desktop 1.2.0 · 2027-01-01 UTC** · [Test report](TESTING.md) · [Security policy](../SECURITY.md) · [1.1 review](SECURITY-REVIEW-1.1.0.md)

## 本次范围

本次维护者复核覆盖目录缓存隔离、凭据外发保护、自然语言指令、快照恢复、批量操作和发布包来源。对仓库历史、十个最终 CI 作业日志、依赖和六个原生平台构建进行了检查。已知模式扫描未发现匹配项。这个结论有范围限制，无法证明所有代码、二进制和第三方服务绝对安全。

- 断网浏览仅限当前方案的近期公开条目。旧共用缓存丢弃。清空缓存或切换方案之后，旧查询结果不会重新写回。
- 检查用户输入时也考虑其他方案和保留快照中的已知受保护值。缓存记录在联网核对前不能直接用于安装。已连接工具的快速查找只读取工具名。
- 条件、否定、复合命令和过期预览需要重新核对。逐项重试时仅选择失败项。真实工具调用始终保留操作确认。
- 保持免登录。未安装第三方 MCP，未向模型发送实测请求。Windows 缺少发行者签名，macOS 尚未公证。请从本项目发布页下载并核对校验值。

## Scope and evidence

This is a maintainer review of the release candidate. It is limited to the repository, its test harness and the environments in the [verification report](TESTING.md). It provides no independent audit or certification.

| Check | Recorded outcome and scope |
| --- | --- |
| [Source and dependencies](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53186070064/job/164700501770) | `pnpm audit` reported zero known vulnerabilities. `go mod verify` passed. `govulncheck` v1.11.0 reported no reachable findings for `./internal/harbor` on Linux. Platform-specific bindings outside that package are outside this result. |
| [History guard](../scripts/audit-history.mjs) | The hosted checkout contained 7 refs, 38 commits, 361 text blobs, 62 binary blobs and 44 release records at scan time. No findings. The guard checks text patterns, workflow permissions and references, and release manifests. Binary files are inventoried separately. |
| [Final CI output](verification/v12-hosted.txt) | The ten job logs returned for runs [53185957894](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53185957894) and [53186070064](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53186070064) were screened for recognizable credential patterns, private key headers, credential-bearing URLs and local workspace paths. No match. Only filtered summaries are included. |
| [Packages](RELEASE.md) | Six read-only builds produced ten native packages. Check the Actions artifact digest and platform manifest before assembly. The distributed Windows x64 installer and portable executable were also tested separately on [Windows 10](verification/v12-windows.txt). |
| [Offline controls](TESTING.md) | Cross-profile protection, stale results, confirmation, selective removal, batch recovery and encrypted catalog reopening were exercised. The assistant was tested locally and with controlled HTTP contracts. |

### Changes in 1.2

- Public catalog records are separated by profile in encrypted storage. Deleting the cache invalidates late arrivals. Old shared pages are discarded during migration. Recheck a listing online before installing. A publisher's claim does not establish package trust.
- Search and provider requests check known protected values across profiles and backed-up state. Tool-name search reads inspected names from active sessions. The quick finder never starts or invokes a server on a match.
- A targeted diagnostic is limited to the selected services. A snapshot review is bound to service state, including relevant changes after review. Unrelated interface preferences can be saved without invalidating that review.
- A canceled batch can leave successful changes in place. Inspect each result before continuing. Never treat selection or a model response as execution consent.

### Controls retained from 1.1

1. **Model requests** use [fixed destinations](../internal/harbor/assistant_provider.go), per-message consent and no HTTP redirects. Ollama uses loopback on port 11434 and rejects explicitly cloud-labelled model IDs. OpenAI uses HTTPS, a bearer header and disabled storage in the request. Only a fixed instruction, the current text and the proposed response format are attached as context. The model ID and generation parameters are sent to the chosen provider. No previous conversation, installation inventory or tool responses are attached.
2. **Suggestions** must be a single JSON object with an allowed intent and four string fields. Duplicate or extra suggestion fields, oversized responses, credential echoes and stale proposals fail closed. A suggestion cannot grant consent, specify an executable or choose an arbitrary RPC method. Text utilities require the original substring. The operator reviews a separate plan before each action.
3. **At rest**, profile keys and saved searches stay inside the encrypted catalog. The system credential service protects the encryption key. The UI uses a presence indicator after saving. Ordinary migration files omit provider keys, saved searches and variable values. A saved public listing still contributes a name and source identifier to the export.
4. **Untrusted metadata** is checked after JSON decoding. Protected values in advertised capabilities block the session. Result strings are redacted, including the credential portion of an Authorization header. Sensitive property names are dropped. Publisher-supplied variable and header defaults are removed before caching or display.
5. **Recovery** checks current file contents before replacing client configuration. A later client rewrite blocks full-file reversal. Selective removal creates a fresh backup and preserves other edits. Review migration previews and reapprove executable paths and installations on a new machine.

### Residual risk

- Pattern checks cannot recognize all short, transformed, split, encoded or novel secrets. Binary contents and unreturned logs were not scanned as plaintext. Public Git metadata and historical Actions output may identify contributors. Keep all future logs free of private details. Review any newly pushed history before publication.
- A local service or package can access what the signed-in user can access. Docker and system package installation may have broader effects. Package signatures and source identity need independent verification. Check every operation and close clients before applying changes. Concurrent writers can still race file replacement.
- A process with access to an unlocked user session can potentially use OS-held credentials. Protect the device. Possession of the database alone does not recover a lost key. Standard backups of the application profile can contain encrypted copies of old client files.
- Inputs are user-controlled. Explicit model messages can contain identifying information. A local model service may use its own network connections. Provider retention and billing rules still apply. This review did not test inference quality, live model services, authenticated third-party sessions or external package installations.
- Windows packages lack an Authenticode publisher signature. macOS bundles use ad hoc signing without Apple notarization. Checksums detect content changes but do not authenticate the publisher. Follow local security policy. Report a concern [privately](../SECURITY.md#report-privately).
