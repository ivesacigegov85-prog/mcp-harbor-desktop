# Security and privacy

The active development line is 0.3.x. This is a preview. No security audit, code signature or production service guarantee is implied.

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
- Client writes verify the original hash and parse the result before replacing files. A different third-party writer can race this check. Close the target client before applying changes. Recovery will refuse an altered destination. Interrupted operations spanning multiple files may need individual restoration from backups.
- Uninstalling the application keeps the profile directory and OS key. Export what you need before removing these manually. Disconnect Harbor-managed launchers in AI clients first. A snapshot can retain old credentials and cannot recover deleted package files.

## 中文安全说明

请使用仓库安全报告入口或维护者 GitHub 主页提供的私密渠道。切勿在公开 Issue 中粘贴密钥、真实配置或日志。0.3.x 属于预览版本。第三方程序拥有当前用户权限，运行前须核对来源与命令。敏感值放入受保护的变量或请求头。配置备份可能含第三方客户端原始密钥，已加密保存在本机。导出前仍需核查路径、参数和地址。定期轮换已暴露的凭据。卸载保留本机数据与系统凭据项，删除前先解除客户端引用并导出需要保留的方案。
