# Working in MCP Harbor Desktop

Read README.md, SECURITY.md and docs/DEVELOPMENT.md before changing runtime behavior. The repository contains a Go application, a React renderer and packaging scripts.

- Keep production independent of the test host. Keep `build/renderer-test` separate from `dist`. Never bundle the `harness` tag, local test profiles or synthetic metrics.
- Use a disposable home, configuration path and key store for tests. The optional OS credential and CLI tests use their own temporary directories.
- Keep all client path decisions and launch approvals in Go. Add an adapter fixture for every supported transport and cases for conflict, malformed files, changed files and exact restoration.
- Do not interpolate package input into a shell. Preserve protected variables through the OS-backed store. Exclude their values from UI state, reports, logs and exports.
- Include Chinese and English copy and verify keyboard navigation, both themes and a 760-pixel window for affected workflows.
- Run `pnpm build` before Go compilation. Check `go vet ./...`, `pnpm coverage` and `pnpm run test:ui`. Use `pnpm desktop` and the platform smoke test for packaging changes.
- Pin modules, package versions and action references. Never commit generated binaries to the source branch. Record verification limits explicitly. Release publication requires maintainer authorization.
