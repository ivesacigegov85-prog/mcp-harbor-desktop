# MCP Harbor Desktop 1.2.0

[GitHub Release · 正式版](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/releases/tag/v1.2.0) · [All downloads · 下载目录](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/tree/v1.2-builds) · [SHA-256](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/releases/download/v1.2.0/SHA256SUMS.txt) · [Source archive · 源码](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/releases/download/v1.2.0/MCP-Harbor-Desktop-1.2.0-source.zip) · [Test matrix · 实测范围](TESTING.md)

Use the build for your operating system and processor. If GitHub opens a file page, choose **Download raw file**. The application itself works offline with its bundled servers and does not require a Harbor account.

根据操作系统和处理器选择一个安装包。点击链接后，如需手动下载，请在文件页面选择 **Download raw file**。下载后可离线使用内置工具，应用本身免登录。

| System / 平台 | Architecture / 架构 | Recommended / 推荐 | Alternate / 备选 |
| --- | --- | --- | --- |
| Windows | x64 | [Setup EXE](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/releases/download/v1.2.0/MCP-Harbor-Desktop-1.2.0-windows-x64-setup.exe) | [Portable ZIP](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/releases/download/v1.2.0/MCP-Harbor-Desktop-1.2.0-windows-x64-portable.zip) |
| Windows | ARM64 | [Setup EXE](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/releases/download/v1.2.0/MCP-Harbor-Desktop-1.2.0-windows-arm64-setup.exe) | [Portable ZIP](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/releases/download/v1.2.0/MCP-Harbor-Desktop-1.2.0-windows-arm64-portable.zip) |
| macOS | Apple silicon | [DMG](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/releases/download/v1.2.0/MCP-Harbor-Desktop-1.2.0-macos-arm64.dmg) | — |
| macOS | Intel | [DMG](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/releases/download/v1.2.0/MCP-Harbor-Desktop-1.2.0-macos-x64.dmg) | — |
| Linux | x64 / amd64 | [DEB](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/releases/download/v1.2.0/MCP-Harbor-Desktop-1.2.0-linux-x64.deb) | [tar.gz](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/releases/download/v1.2.0/MCP-Harbor-Desktop-1.2.0-linux-x64.tar.gz) |
| Linux | ARM64 | [DEB](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/releases/download/v1.2.0/MCP-Harbor-Desktop-1.2.0-linux-arm64.deb) | [tar.gz](https://github.com/ivesacigegov85-prog/mcp-harbor-desktop/releases/download/v1.2.0/MCP-Harbor-Desktop-1.2.0-linux-arm64.tar.gz) |

## Verify the download · 校验文件

Compare the full value with the line for the same filename in `SHA256SUMS.txt`. Use the example that matches your OS and replace the filename as needed. A checksum detects a changed download. It cannot establish the publisher’s identity. If it differs, stop and report the filename privately.

对照清单中同名文件的完整 SHA-256。下列命令只读取文件。若校验不一致，请停止安装。校验和不能证明发行者身份。请遵守设备的安全策略，不要关闭系统保护。

```powershell
Get-FileHash -Algorithm SHA256 -LiteralPath .\MCP-Harbor-Desktop-1.2.0-windows-x64-setup.exe
```

```sh
# macOS
shasum -a 256 MCP-Harbor-Desktop-1.2.0-macos-arm64.dmg
# Linux
sha256sum MCP-Harbor-Desktop-1.2.0-linux-x64.deb
```

## Windows

1. Check **Settings → System → About → System type**. Use ARM64 on Windows on Arm. The native installer checks OS, CPU and the [Microsoft WebView2 Runtime](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/distribution). If it is missing, the interactive installer offers to open Microsoft’s page. It never downloads the runtime silently.
2. Close the app from its tray menu and stop clients using its launcher. Run Setup. It installs for the current user and registers a Start menu shortcut and uninstaller. Keep the existing installation path to upgrade. Windows packages have no Authenticode signature and may trigger a warning.
3. Alternatively, extract the ZIP to a stable folder and start `Harbor.exe`. The portable version still uses the account’s normal data directory and Credential Manager.

在“设置 → 系统 → 系统信息”检查处理器类型。安装器会检查 Windows 版本、架构及 WebView2。升级前退出托盘并关闭调用 Harbor 的客户端，沿用原目录安装即可。安装版为当前用户写入开始菜单和卸载项。便携版需解压到固定目录运行，同样使用当前用户的配置与系统凭据库。程序未做发行者签名。

## macOS

Select Apple silicon or Intel under **About This Mac**. Open the disk image, drag **MCP Harbor Desktop** to **Applications**, then eject the image. Start the copy in Applications with Keychain unlocked. The bundle declares macOS 12 as its minimum. Only macOS 15 was exercised. An ad hoc signature is present. There is no Developer ID signature or Apple notarization. If your security policy blocks the app, use an approved [local build](DEVELOPMENT.md) or wait for a signed distribution.

从“关于本机”确认芯片类型，打开 DMG，把应用拖入“应用程序”后推出映像。请从固定位置启动，并解锁钥匙串。程序声明最低版本为 macOS 12，实际测试仅覆盖 macOS 15。当前仅有本地签名，未经过 Apple 公证。若系统安全策略阻止运行，请使用获准的本地构建，或等待已签名版本。

## Linux

Ubuntu 24.04 is the tested distribution. Inspect the .deb with the system package manager, review dependencies and approve the installation if appropriate. It installs `/usr/bin/mcp-harbor`, application menu files and a profile for that executable under `/etc/apparmor.d/mcp-harbor`. It requires GTK 4, WebKitGTK 6.0, D-Bus and an unlocked Secret Service such as GNOME Keyring. A desktop tray host is needed for tray visibility.

The Debian package allows WebKit to create the user namespace needed for its sandbox on [Ubuntu 24.04](https://documentation.ubuntu.com/release-notes/24.04/). The alternate tar archive contains the same executable and desktop files, without the system policy. Unpack in a private directory and launch `usr/bin/mcp-harbor` inside it on a compatible system. If namespace restrictions prevent startup, use the native Debian package. Leave browser sandboxing and system-wide restrictions enabled.

已测 Ubuntu 24.04。建议在系统软件管理器中打开 DEB，先检查依赖和管理员权限。安装会加入菜单、可执行文件和仅针对 `/usr/bin/mcp-harbor` 的 AppArmor 规则，供 WebKit 沙箱创建用户命名空间。需要 GTK 4、WebKitGTK 6、D-Bus 和已解锁的密钥环。tar.gz 提供相同程序，不包含系统策略。在限制用户命名空间的系统上优先用 DEB，保留系统和浏览器的安全设置。

## Upgrading from 1.1 · 从 1.1 升级

Export your current profile, keep the prior installer, quit Harbor from the tray and close clients that use it. Keep the same OS account, application location and credential store. Do not copy the encrypted database to a new computer. Use Migration and supply protected variables on the target machine. The old shared search cache is retired. Search again in each profile to populate its offline catalog.

先导出方案并保留原安装包。退出托盘里的 Harbor，关闭引用它的客户端。原地升级请沿用原账户、路径和系统凭据。换电脑请通过导入迁移文件恢复，再补填受保护变量。旧版共用的搜索缓存不再展示，升级后在每个方案重新搜索即可建立独立的离线目录。

## First run · 首次运行

Start **Harbor Toolbox** and try **Playground → text_stats**. No external program is needed. Only add a package after checking its origin, required permissions and exact commands. The [Chinese user guide](USER_GUIDE.zh-CN.md) and [English quick start](../README.md#quick-start) explain profile transfer and recovery.

首次打开可先启动 Harbor Toolbox，在“调试工作台”调用 `text_stats`。内置工具不需要任何第三方 MCP。安装外部服务前请核实来源、权限和命令。

## Remove and recover · 卸载与恢复

Restore client entries that depend on Harbor before removing the app. Export the profile if needed. On Windows use Installed Apps or `Uninstall.exe`. Deleting the portable application removes only those program files. User data and OS-backed keys remain for recovery. Client files, user-owned programs and Docker images are not deleted.

卸载前建议先从“客户端 → 备份与恢复”撤销相关引用，并在“设置 → MCP Migration”导出需要保留的方案。Windows 可在系统应用列表中卸载，便携包可在退出后删除程序目录。应用配置默认保留在 `%APPDATA%\MCP Harbor Desktop`，macOS 使用 `~/Library/Application Support/MCP Harbor Desktop`，Linux 使用 `$XDG_CONFIG_HOME/MCP Harbor Desktop` 或 `~/.config/MCP Harbor Desktop`。不要单独删除系统凭据项，否则加密配置可能无法恢复。


On macOS quit and remove the application bundle. On Linux use the package manager to remove `mcp-harbor`, or remove the unpacked program folder for the tar version. Keep the encrypted user data and OS credential together. Use **Settings → MCP Migration** to move to another account.

macOS 请退出后移除应用包，Linux 使用系统包管理器卸载 `mcp-harbor`，解压版可移除程序目录。跨账户或跨设备请使用迁移功能。
