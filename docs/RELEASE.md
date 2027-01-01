# Release engineering

## Reproduce a package

Build on the target operating system. Follow [DEVELOPMENT.md](DEVELOPMENT.md) first. Run the following in a clean checkout with an empty ignored `release` directory.

```sh
pnpm install --frozen-lockfile
go mod verify
pnpm build
go vet ./...
pnpm coverage
pnpm exec playwright install chromium
pnpm run test:ui
pnpm desktop
```

For Windows x64, install the build-only resource generator using `go install github.com/tc-hib/go-winres@v0.3.3` and make NSIS 3.11 available on PATH or set `MAKENSIS` to its full path. The [CI file](../.github/workflows/desktop.yml) pins a portable NSIS archive with its SHA-256. The installer is per-user and uses the current account’s Start menu. It needs the Microsoft WebView2 Runtime. `pnpm smoke` runs the actual installer in an isolated directory with registration disabled, verifies its payload, makes a local MCP request, uninstalls, checks for unrelated file preservation and repeats the protocol test on the extracted portable package.

On macOS the script builds an app bundle, generates the ICNS, signs locally with an ad hoc identity and uses `ditto` for the zip. It is not signed with a Developer ID or notarized. On Linux the script builds a gzip tarball and, with `dpkg-deb`, a Debian package. Run `node scripts/smoke.mjs /path/to/the/executable` on the unpacked target. Inspect notices and shared library requirements on that platform.

The script collects dependency notices, compresses the application and writes a platform-specific SHA-256 manifest. Verify the printed filenames. Archive the source with `git archive --format=zip --prefix=mcp-harbor-desktop/ -o release/source.zip HEAD`. The final aggregate checksum file should cover the packages and source archive and exclude itself.

## Experimental cross-builds

Run `pnpm cross` to produce x64 and ARM64 macOS app zips and Linux Debian packages in `release/`. Limit the targets with `pnpm cross linux-amd64 linux-arm64` or `pnpm cross darwin-arm64 darwin-amd64`. The script uses the [experimental Wails purego backend](https://wails.io/experimental/purego/) with CGO disabled, collects per-target dependency notices, then checks the archive contents, architecture and executable mode. These artifacts are marked `experimental`. Cross-compilation cannot verify desktop startup, system credential access, process controls, tray integration or removal on another operating system.

## Release review

- Check that `package.json`, `internal/harbor/model.go`, `packaging/windows/winres.json` and release notes agree. Review dependency license files and source attribution. Confirm the final project identity.
- Run the [test matrix](TESTING.md). Require real checks of install, relaunch, tray, client changes, rollback, credential access, interrupted update and uninstall on every claimed platform.
- For refreshed media use `pnpm demo` in a disposable session. Check all frames for identifiers and private paths.
- The CI workflow builds artifacts on manual dispatch, pull requests and version tags. It has read-only repository permissions and does not create a GitHub Release. Hosted runners can use billable minutes.
- Do not tag, publish, sign with an account, change repository visibility or enable paid resources without owner approval. Obtain signing and notarization evidence before claiming a trusted production package.
- Keep backups and recovery notes. If a regression is confirmed, stop distribution of the affected build, provide a verified replacement and document any data migration. Do not overwrite published checksums silently.
