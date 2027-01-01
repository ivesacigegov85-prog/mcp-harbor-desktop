# Security and privacy

The maintained line is 1.2.x. See the [1.2.0 release review](docs/SECURITY-REVIEW.md). Independent security review, publisher signing and Apple notarization remain outstanding. Use GitHub Releases or the dedicated versioned builds branch. Compare the complete SHA-256 digest before installing.

The profile-specific offline catalog stores encrypted public metadata locally. Clear it from Discover → Offline catalog. A cache entry is never sufficient to approve setup. Quick search reads tool names from the current profile’s connected sessions. Neither operation starts a service.

## Report privately

Use the repository’s **Security → Report a vulnerability** option if enabled. Otherwise use a private contact method on the owner’s GitHub profile or request a private reporting channel without disclosing the issue. Do not put sensitive details in public issues or pull requests. Include affected versions, impact and a minimal reproduction using synthetic data. Rotate any exposed credentials at the issuer.

## Trust boundaries

- The production desktop UI is bundled. It has no public management API. The separate `harness` build is for automated testing only. Do not distribute it. Renderer text and tool responses are untrusted. The application neither interprets them as HTML nor grants a tool permission based on its description.
- Local commands, packages and their children run with your account's access. A working directory, virtual environment and filtered environment variables do not isolate a hostile program. Check the executable, arguments, package source, requested folders and selected clients before proceeding. Package managers can use their own settings, caches and trust stores. Docker’s daemon may have broad privileges. A version tag can be mutable.
- Registry entries are publisher-supplied metadata. They are not safety endorsements. Searches, popularity ranking, metadata checks, update requests, installations and configured remote connections send data to the selected services. An active connection is probed periodically. No account, analytics service or Harbor backend is required.
- Use protected variables and headers for secrets. A random AES-256-GCM key is held by Windows Credential Manager, macOS Keychain or Linux Secret Service. SQLite stores encrypted catalog records, client backup contents, snapshots, cached listings and event payloads. Filenames, record keys, counts and file sizes are visible. Someone with access to the same unlocked OS account may be able to read secrets. Losing the key can make the data unrecoverable. No plaintext key fallback is provided.
- The desktop and local launcher supply variable values to the selected child process. Configurations distributed to other clients can cause that launcher to run outside Harbor. Keep the executable at its configured path. Clients can start their own processes. Removing a server in Harbor does not edit third-party files. Restore client changes separately.
- Normal migration files omit all variable and header values. Paths, labels, URLs, command arguments, tags and source names are retained. Common credential formats and credential-bearing flags are blocked, but arbitrary secrets are impossible to identify by pattern alone. Review the preview and never put credentials in these fields. Never share the database, client backups or browser profiles.
- Logs contain event codes, timestamps, identifiers, safe operation labels and timings. No raw stderr, request arguments or result bodies are persisted as history. A malicious server can echo confidential data in its output. Inspect responses and screenshots before sharing. Tool execution, resource reads and prompt requests require confirmation. Review the redacted Doctor report before sending it.
- Client writes verify the original hash and parse the result before replacing files. A different third-party writer can race this check. Close the target client before applying changes. Full recovery refuses an altered destination. Selective removal requires a fresh preview and unchanged generated entries. It preserves other edits and creates an encrypted reverse backup. Interrupted operations spanning multiple files may need individual restoration from backups.
- Uninstalling the application keeps the profile directory and OS key. Export what you need before removing these manually. Disconnect Harbor-managed launchers in AI clients first. A snapshot can retain old credentials and cannot recover deleted package files.

- A saved listing contains the source and name only. No automatic lookup occurs on launch or import. Those two labels are included in portable exports. The downloads panel holds session state in memory. Installed package metadata and redacted activity persist locally.
- On Linux the Debian package ships [an AppArmor profile](packaging/linux/mcp-harbor.apparmor) targeting `/usr/bin/mcp-harbor`. It enables the user namespace needed by the WebKit web process on restricted systems. The profile uses unconfined mode and does not sandbox user-launched MCP servers. Installing or removing the package requires administrator permission. Never disable system-wide controls to run the tarball.
- Clients using `--launch` can start a configured service independently. Remove those entries before uninstalling Harbor or moving the executable. Credentials are available to programs you authorize. Do not run an untrusted program under an account that has access to sensitive data.

## Assistant and directory

Offline command matching is the default. Search suggestions do not query the network until selected. Saved searches belong to one profile, with a limit of 20, and are excluded from migrations. Comparing loaded records makes no extra network calls. Directory metadata is supplied by third parties. Verify each publisher and domain.

Ollama uses only HTTP loopback at 127.0.0.1:11434. Verify the program listening there and its own cloud settings. OpenAI uses the fixed HTTPS Chat Completions endpoint with storage disabled in the request. A key is encrypted with the same OS-backed vault as the catalog and scoped to the selected profile. Switching modes does not send a prompt. Each approved model request includes the current text and a fixed system instruction and schema. Never type credentials into chat. Provider terms, retention and fees may apply. Clear the panel or close it to discard the visible session. Advice is untrusted text. It can be wrong. Treat it as a suggestion only.

## 中文安全说明

请使用仓库安全报告入口或维护者 GitHub 主页提供的私密渠道。切勿在公开 Issue 中粘贴密钥、真实配置或日志。当前维护 1.2.x，尚未完成独立审计、可信发行者签名和 Apple 公证。第三方程序拥有当前用户权限，运行前须核对来源与命令。敏感值放入受保护的变量或请求头。配置备份可能含第三方客户端原始密钥，已加密保存在本机。导出前仍需核查路径、参数和地址。定期轮换已暴露的凭据。卸载保留本机数据与系统凭据项，删除前先解除客户端引用并导出需要保留的方案。

助手默认使用本机指令。模型请求逐条确认，只附带当前输入、固定指令和返回格式。不会附加历史对话、服务列表或工具输出。Ollama 仅连接本机固定端口，请核对模型服务自己的云端设置。OpenAI 使用固定 HTTPS 地址，API 密钥按方案加密保存。模型输出没有执行权限。切勿在问题里填写敏感信息。保存的搜索词不导出。上述检查属于项目自身的[安全审查](docs/SECURITY-REVIEW.md)。

心愿单里的来源和名称随方案导出。其他客户端改写文件后，整份恢复会停止。若选择只撤销原有新增项，程序会重新校验、加密备份并保留外部修改。Linux DEB 安装会为指定程序加入 WebKit 所需的 AppArmor 规则。该规则不会把第三方程序放进沙箱。
