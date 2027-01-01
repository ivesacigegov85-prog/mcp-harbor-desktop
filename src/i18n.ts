import type { Locale } from './api'
import { translations } from './extensions'
export type Translate = (zh: string, en: string) => string
const issues: Record<string, [string, string]> = {
  assistantInput: [
    '请使用不含凭据的单行短句，最多 2048 字节。',
    'Use a short single line without secrets, up to 2048 bytes.',
  ],
  assistantText: [
    '请在冒号后输入原文，例如“统计字数：你好”。',
    'Include the original text after a colon, e.g. “Count words: hello”.',
  ],
  assistantBuiltin: [
    '请先在发现页面添加对应的内置工具。',
    'Add a compatible built-in server in Discover first.',
  ],
  assistantZone: [
    '请使用 IANA 时区名称，例如 Asia/Shanghai。',
    'Use an IANA time zone such as Asia/Shanghai.',
  ],
  assistantKey: [
    '请核对当前方案的 API 密钥与权限。',
    'Check the API key and permissions for this profile.',
  ],
  assistantConnection: [
    '模型连接失败。检查网络或本机 Ollama 服务，或改用离线指令。',
    'Model unavailable. Check your network or local Ollama server, or use offline commands.',
  ],
  assistantModel: [
    '请核对模型名称、可用性及结构化输出支持。',
    'Check the model name, availability and structured output support.',
  ],
  assistantReply: [
    '无法安全读取模型建议。请换一种说法或使用离线指令。',
    'Invalid model suggestion. Try rephrasing or use offline commands.',
  ],
  notChecked: [
    '诊断达到时间上限。请单独测试此服务。',
    'The diagnostic time limit was reached. Test this connection individually.',
  ],
  reviewPath: [
    '请核对本机可执行文件和参数中的路径，尤其是另一台电脑上的绝对路径。',
    'Review this executable and any paths in its arguments on the destination computer.',
  ],
  invalid: [
    '格式不正确。检查名称和服务 ID，ID 仅支持英文、数字、短横线和下划线。',
    'Check the name and ID. Use letters, digits, hyphens or underscores for the ID.',
  ],
  missing: [
    '缺少必填的环境变量或请求头。请编辑服务并补全。',
    'A required variable or header is missing. Edit the server to supply it.',
  ],
  variable: [
    '变量名重复、格式错误或属于保留请求头。请检查名称和换行符。',
    'Check for duplicate names, line breaks or reserved headers.',
  ],
  command: [
    '请填写可执行文件名或绝对路径，参数请逐行单独填写。',
    'Use an executable name or absolute path. Enter arguments separately.',
  ],
  dependency: [
    '找不到所需程序。请安装相应运行时，重启应用，或填写完整路径。',
    'Required executable not found. Install the runtime, restart Harbor or set an absolute path.',
  ],
  wrapper: [
    '无法安全执行脚本包装器。请改用 node、python 等可执行程序和脚本路径。',
    'Use the runtime executable with the script path instead of a shell wrapper.',
  ],
  protocol: [
    '未收到有效 MCP 响应。核对传输方式、参数和地址，必要时启用旧版握手。',
    'Invalid MCP response. Check transport, arguments and endpoint, or try legacy initialization.',
  ],
  exited: [
    '服务进程提前退出。核对运行参数、工作路径、依赖和所需权限。',
    'The process exited. Check arguments, paths, dependencies and permissions.',
  ],
  timeout: [
    '连接超时。检查网络或本地依赖后重试。',
    'Connection timed out. Check network access and local dependencies, then retry.',
  ],
  network: [
    '连接失败。检查网络、代理、主机地址和端口。',
    'Connection failed. Check your network, proxy, host and port.',
  ],
  endpoint: [
    '未找到 MCP 端点。确认 /mcp 或 /sse 路径及传输类型。',
    'Endpoint unavailable. Check the /mcp or /sse path and transport.',
  ],
  auth: [
    '服务拒绝访问。检查请求头和令牌权限。需要 OAuth 的服务请在原客户端授权。',
    'Access denied. Check headers and token scopes. Use the original client for OAuth.',
  ],
  tls: [
    '无法验证服务器证书。请检查系统时间和证书链。',
    'Cannot verify the server certificate. Check the system clock and certificate chain.',
  ],
  review: [
    '迁移的服务需要复核。先检查命令、路径和变量，再启动。',
    'Review the imported command, paths and variables before starting.',
  ],
  stopped: ['服务未运行。请先启动再试。', 'Start the server before connecting.'],
  unknown: ['找不到这个项目。请刷新后重试。', 'Item unavailable. Refresh and retry.'],
  internal: ['操作失败。请刷新或运行诊断。', 'Operation failed. Refresh or run diagnostics.'],
  storage: [
    '无法打开本地数据库。检查磁盘空间和用户目录权限。',
    'Cannot access local data. Check free space and user directory permissions.',
  ],
  locked: [
    '系统凭据库未解锁或密钥不可用。请检查凭据管理器、钥匙串或 Secret Service 后重试。',
    'Unlock the OS credential store or restore its key. Check Credential Manager, Keychain or Secret Service.',
  ],
  format: [
    '文件损坏、结构不受支持或包含重复字段。请先修复原文件。',
    'Invalid document, duplicate key or unsupported structure. Repair the original file first.',
  ],
  conflict: [
    '存在同名配置，已停止写入。请更改服务 ID 或选择其他目标。',
    'A different entry already uses this ID. Choose another ID or destination.',
  ],
  drift: [
    '文件或方案已发生变化。请重新预览，核对后再操作。',
    'The file or profile changed. Preview it again before proceeding.',
  ],
  partial: [
    '部分文件已被外部修改。请在备份列表中逐一核对。',
    'Some files changed externally. Review each file in Backups.',
  ],
  unsafePath: [
    '目标不是安全的常规文件。请检查路径、符号链接和文件大小。',
    'Check the file path, symlinks and file size. A regular file is required.',
  ],
  read: ['无法读取配置文件。检查访问权限。', 'Cannot read the configuration. Check file permissions.'],
  write: [
    '无法写入配置。请检查目录权限、空闲空间或文件锁。',
    'Cannot write the file. Check directory permissions, free space and file locks.',
  ],
  exists: ['文件已存在。请选择新文件名。', 'File already exists. Choose a different name.'],
  sensitive: [
    '检测到疑似凭据或不安全的文本。密钥只能填入受保护的变量或请求头。',
    'Potential credential or unsafe text. Use protected variables or headers for keys.',
  ],
  url: [
    '使用 HTTPS，或仅限本机的 HTTP。移除用户名、密码、查询参数和片段。',
    'Use HTTPS or loopback HTTP. Omit user info, query strings and fragments.',
  ],
  remoteSecret: [
    '不会把受保护的请求头写进客户端。请在目标客户端单独配置认证。',
    'Protected headers are never copied to clients. Set up authentication in the target client.',
  ],
  unsupported: [
    '该客户端不支持此传输方式。请取消该组合。',
    'This client does not support the selected transport. Deselect this pair.',
  ],
  limit: [
    '项目过多或内容超出大小限制。请减少内容。',
    'Too many items or the content exceeds the size limit.',
  ],
  noBackup: [
    '没有可用的上一次正常配置。先完成一次成功的连接检查。',
    'No earlier working configuration. Run a successful connection check first.',
  ],
  json: ['请输入有效的 JSON 对象。', 'Enter a valid JSON object.'],
  arguments: [
    '参数未通过校验。请检查类型和必填字段。',
    'Invalid arguments. Check required fields and types.',
  ],
  schema: [
    '无法在本地验证此 Schema。外部引用不会被下载。',
    'This schema cannot be validated locally. Remote references are never fetched.',
  ],
  confirm: ['此操作需要明确确认。', 'Explicit confirmation is required.'],
  busy: ['服务正在执行其他操作，请稍后重试。', 'The server is busy. Try again shortly.'],
  package: [
    '不支持该包或版本。请选择有效的固定版本。',
    'Unsupported package or version. Choose a pinned release.',
  ],
  reinstall: [
    '本机尚未安装此版本。请复核来源和命令并重新安装。',
    'This version is missing locally. Review its source and reinstall.',
  ],
  entry: [
    '没有找到唯一的可执行入口。请检查包说明，并填写入口名。',
    'Executable not identified. Check the package and specify an entry point.',
  ],
  cleanup: [
    '配置已移除，但仍有被占用的安装文件。请先关闭使用该服务的程序。',
    'Configuration removed. Some files are locked. Close applications that use this server.',
  ],
  engine: [
    '运行时版本不满足包声明或无法验证。请检查版本要求。',
    'The runtime version is incompatible or could not be verified. Check requirements.',
  ],
  platform: [
    '此包不支持当前操作系统，请换用兼容版本。',
    'This package excludes the current operating system. Choose a compatible release.',
  ],
  architecture: [
    '此包不支持当前 Node.js 架构。请选择兼容的软件包或 Node.js 版本。',
    'This package does not support your Node.js architecture. Choose a compatible package or Node.js build.',
  ],
  docker: [
    'Docker 引擎未就绪。请启动 Docker 并检查权限。',
    'Docker is unavailable. Start the engine and verify permissions.',
  ],
  cancelled: ['安装已取消，原配置已保留。', 'Installation canceled. Existing settings preserved.'],
  installFailed: [
    '安装未完成。检查网络、运行时、平台支持和包入口。原配置已保留。',
    'Install failed. Check network access, runtime, platform and entry point. Previous configuration preserved.',
  ],
  upstream: [
    '上游服务未返回有效记录，请检查包名和版本或稍后重试。',
    'No matching record from the upstream service. Check the name and version, or retry.',
  ],
  rate: ['上游访问受限。请稍后再试。', 'The upstream service limited access. Try again later.'],
  noRank: [
    '未取得可验证的仓库星标数据。请稍后重试。',
    'No verified star counts available. Retry later.',
  ],
  manual: ['需在原始来源手动核查版本。', 'Check the release at the original source.'],
}
export function problem(e: unknown, t: Translate) {
  const k = e instanceof Error ? e.message : String(e)
  return t(...(Object.hasOwn(issues, k) ? issues[k] : issues.internal))
}
export const translate =
  (lang: Locale): Translate =>
  (zh, en) =>
    lang === 'zh' ? zh : (translations[lang]?.messages?.[en] ?? en)
const events: Record<string, [string, string]> = {
  opened: ['已打开工具库', 'Library opened'],
  start: ['启动服务', 'Server started'],
  restart: ['重启服务', 'Server restarted'],
  stop: ['停止服务', 'Server stopped'],
  check: ['连接检查通过', 'Connection verified'],
  save: ['保存配置', 'Configuration saved'],
  remove: ['移除服务', 'Server removed'],
  switch: ['切换方案', 'Profile switched'],
  snapshot: ['创建快照', 'Snapshot created'],
  restore: ['恢复配置', 'Configuration restored'],
  sync: ['应用到客户端', 'Client settings applied'],
  detach: ['撤销新增服务', 'Added entries removed'],
  import: ['导入方案', 'Profile imported'],
  install: ['安装服务', 'Package installation'],
  cancelInstall: ['取消安装', 'Installation canceled'],
  rollback: ['回滚到正常配置', 'Configuration rolled back'],
  tool: ['调用工具', 'Tool call'],
  resource: ['读取资源', 'Resource read'],
  prompt: ['获取提示词', 'Prompt request'],
  doctor: ['诊断完成', 'Diagnostics completed'],
  error: ['连接异常', 'Connection failed'],
}
export function eventName(k: string, t: Translate) {
  return events[k] ? t(...events[k]) : k
}
