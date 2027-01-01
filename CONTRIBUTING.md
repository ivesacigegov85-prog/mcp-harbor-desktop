# Contributing to MCP Harbor Desktop

Contributions are welcome in English or Chinese. Start with the [development guide](docs/DEVELOPMENT.md). For a new integration include a primary source and note which operating systems and client versions you tested.

## Before opening a change

1. Reproduce the problem in a temporary profile or with the built-in Toolbox. Search existing issues. Send sensitive defects through [private reporting](SECURITY.md).
2. For a new workflow, explain the user goal, affected files, requested permissions, possible failure and how to undo it. Keep changes focused and preserve existing configuration.
3. Develop against a disposable home directory. Never use your actual AI client files in tests. Fixtures must be synthetic and safe to publish. Label fixtures in tests and keep them out of production.
4. Add regression coverage including refusals and cancellations. Update the Chinese and English UI, [user guide](docs/USER_GUIDE.zh-CN.md) and relevant compatibility notes.
5. Run the checks below and include the results, the operating system and anything you could not test. A green job on one runner does not establish support for every platform.

```sh
pnpm install --frozen-lockfile
pnpm build
go vet ./...
pnpm coverage
pnpm exec playwright install chromium
pnpm run test:ui
```

Use `gofmt` for Go and `pnpm format` for application TypeScript, CSS and scripts. Keep core statement coverage at or above 80%. Tests that use a public service, OS credential store or installed client are opt-in. Document any new environment variables.

## Pull requests

Describe the change and the evidence. Attach sanitized screenshots or a short reproduction when relevant. Keep a backup before changing persistent formats, include a downgrade strategy and document incompatible changes. Use the [adapter](docs/ADAPTERS.md) or [extensions guide](docs/EXTENSIONS.md) for new integrations. Do not add automatic network calls, downloaded executable plugins or unreviewed install hooks.

By submitting code you agree to contribute it under the project [MIT license](LICENSE). Credit external sources and include required notices. Please follow the [code of conduct](CODE_OF_CONDUCT.md).

## 中文说明

欢迎提交中文 Issue 和 PR。先说明要解决的问题，再给出最小复现、影响范围、撤销方法和验证记录。配置测试必须使用临时目录。请勿上传真实配置、认证信息、客户数据或未经检查的日志。界面更改请验证中英文、两种主题、窄窗口和键盘操作。发现安全问题请使用私下渠道。
