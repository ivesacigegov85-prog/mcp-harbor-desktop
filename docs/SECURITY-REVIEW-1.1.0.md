# Pre-publication security review · 公开前安全审查

**MCP Harbor Desktop 1.1.0 · 2027-01-02** · [Security policy](../SECURITY.md) · [Verification](TESTING-1.1.0.md) · [Release process](RELEASE.md)

## 结论与边界

项目维护侧对本次候选版本做了代码、依赖、仓库历史和分发检查。下述检查未发现阻止源码公开的明文凭据或已知依赖告警。检查结果仅覆盖指定版本和时间，不能保证没有漏洞。未由独立机构审计。

- 默认使用中英文离线指令。点击模型发送前展示服务商、模型和本轮文本。模型只提供建议，执行仍由用户决定。内置工具参数须复核，安装、配置写入、恢复沿用原审批流程。
- 模型密钥按方案加密。日志、常规导出、诊断和界面状态不返回已保存的密钥。目录默认字段和工具回显按不可信输入处理。历史消息、工具结果、配置和已安装服务清单不会自动加入模型请求。用户自行输入的文字可能包含隐私，请勿粘贴密钥。
- 审查范围涵盖 Git 可达历史、敏感文件名、常见凭据格式、工作流权限和依赖。对 16 次运行中可读取的 58 份任务日志进行了敏感格式检查，未发现匹配项。历史版本的二进制包做摘要核对，未做逆向审计。检查不会证明任意格式的秘密都能被识别。
- 第三方命令拥有当前用户权限。生产环境使用本机 WebView，测试桥独立构建。没有安装第三方 MCP、登录客户端、调用付费模型或启用遥测。当前 Windows 安装包无可信发行者签名，macOS 只有本地签名，未公证。

## Scope and evidence

The [read-only audit job](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/actions/runs/53165531385/job/164635575978) used the [application tree](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/tree/fd19b3f9307c0655f0b44049a6539507728ff61b) also used by the native builders. The final source adds documentation and selected result lines. Checks on this page are project-maintainer checks. Independent assessment, publisher authentication and a review of arbitrary third-party binaries remain outside their scope.

| Area | What ran | Result |
| --- | --- | --- |
| Git history | [History guard](../scripts/audit-history.mjs) across 6 refs and 32 commits. Check paths, text, commit messages, workflow permissions and pinned action revisions | 300 unique text objects, 2,041,371 text bytes, 51 binary objects classified, 33 historical package digest records matched. No rule findings |
| GitHub Actions | Review retrieved logs before a [visibility change](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/managing-repository-settings/setting-repository-visibility). Check for common credential patterns, credential-bearing URLs and local workspace paths | Scanned 58 retrievable job logs across 16 runs. No matching lines. See [selected job output](verification/v11-hosted.txt) |
| Dependencies | Frozen pnpm lockfile, pnpm audit, Go module verification, govulncheck v1.11.0 on the hosted core and locally on Windows with ./... | No reported vulnerabilities or module checksum errors at review time. The checks depend on the available advisories and build targets |
| Runtime separation | [CI](../.github/workflows/qualify.yml), [production builder](../scripts/build.mjs), actual package tests, separate Playwright test host | Only production assets go into installers. Distribute packages from the six successful native jobs. Reject altered files and duplicate manifest entries |
| Assistant | [Provider contract tests](../internal/harbor/assistant_test.go) and [renderer tests](../tests/assistant.spec.ts) | Consent, destination, request body, key separation, refusal of redirects, invalid output, stale state and cancellation checked without a live provider |
| Data handling | [Metadata and result handling](../internal/harbor/privacy_test.go), [client conflict cases](../internal/harbor/clients_test.go), [key storage and launch](../internal/harbor/safety_test.go) | Tested with synthetic values, disposable credentials and actual SDK sessions. No production credentials used |

### Controls added or tightened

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
