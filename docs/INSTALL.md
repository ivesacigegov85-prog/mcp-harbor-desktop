# Download and install · 下载与安装

[Preview packages / 预览包](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/tree/preview-builds) · [SHA-256](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/blob/preview-builds/SHA256SUMS.txt) · [Test report / 验证范围](TESTING.md)

## Windows x64

| 0.3.0 preview | How to use / 使用方式 |
| --- | --- |
| [Installer · 安装程序](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/blob/preview-builds/MCP-Harbor-Desktop-0.3.0-windows-x64-setup.exe?raw=1) | Run setup in your user account. Open **MCP Harbor Desktop** from Start. 双击运行安装程序，从开始菜单启动。 |
| [Portable zip · 便携包](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/blob/preview-builds/MCP-Harbor-Desktop-0.3.0-windows-x64-portable.zip?raw=1) | Extract everything to a stable directory and open **Harbor.exe**. 解压到固定目录后运行，勿直接在压缩包内启动。 |

Windows 10 x64 was tested. Windows 11 has not been run here. Windows needs [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/). Get it from Microsoft if missing. No administrator permission is requested by the Harbor installer. The default destination is `%LOCALAPPDATA%\Programs\MCP Harbor Desktop`. Quit the running app, including its tray menu and active client launchers, before an update.

安装包未做发行者签名。请核对你信任的来源与校验和，遵循本机安全策略。遇到系统阻止运行时请先核查来源或自行从源码构建。无需安装开发环境。需要运行第三方 MCP 时，按该服务的要求检查依赖即可。便携版仍然使用当前账户的凭据库和配置目录，不能通过复制程序来搬运凭据。

To verify the downloaded file in PowerShell, compare its SHA-256 with the manifest above. A checksum detects changed bytes. It does not authenticate an unknown publisher.

```powershell
Get-FileHash -Algorithm SHA256 .\MCP-Harbor-Desktop-0.3.0-windows-x64-setup.exe
```

## macOS and Linux · 实验构建

Look for `experimental` packages in the [preview branch](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/tree/preview-builds). These are cross-compiled with the [experimental Wails purego backend](https://wails.io/experimental/purego/). They have not been run on these operating systems. Use the [native build](DEVELOPMENT.md) for development and platform verification. No Apple Developer ID signature or notarization is supplied. Follow platform security policies.

- macOS uses the `arm64` zip for Apple silicon and the `x64` zip for Intel. Extract the app bundle and keep it at a stable path. It needs an unlocked Keychain. macOS may decline to run an unsigned build.
- Linux packages target Debian-family systems with GTK 4, WebKitGTK 6.0 and a Secret Service provider. Match architecture to the device. Use the OS package manager to inspect dependencies and requested privileges before installing. Standard desktop environments may need a system tray extension.
- macOS 请按处理器类型选择压缩包。Linux 请使用匹配架构的 Debian 包并先检查依赖。两类均为实验构建，未进行对应操作系统的安装、启动或签名验证。需要稳妥使用时请先在独立环境中验证。

## Remove and recover · 卸载与恢复

Restore client entries that depend on Harbor before removing the app. Export the profile if needed. On Windows use Installed Apps or `Uninstall.exe`. Deleting the portable application removes only those program files. User data and OS-backed keys remain for recovery. Client files, user-owned programs and Docker images are not deleted.

卸载前建议先从“客户端 → 备份与恢复”撤销相关引用，并在“设置 → MCP Migration”导出需要保留的方案。Windows 可在系统应用列表中卸载，便携包可在退出后删除程序目录。应用配置默认保留在 `%APPDATA%\MCP Harbor Desktop`，macOS 使用 `~/Library/Application Support/MCP Harbor Desktop`，Linux 使用 `$XDG_CONFIG_HOME/MCP Harbor Desktop` 或 `~/.config/MCP Harbor Desktop`。不要单独删除系统凭据项，否则加密配置可能无法恢复。
