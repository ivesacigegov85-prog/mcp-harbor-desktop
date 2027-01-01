# Release engineering

## Preflight for 1.2

Run `pnpm audit:history` in a full checkout of all branches, then `pnpm audit`, `go mod verify` and `go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...` on a host with native headers. The read-only hosted audit scans the core Go package. The history check reports pattern matches without printing raw values. Inspect the scope and residual risks in [the review](SECURITY-REVIEW.md). A release archive is a separate deliverable.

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

For Windows x64 and ARM64, install the build-only resource generator using `go install github.com/tc-hib/go-winres@v0.3.3` and make NSIS 3.11 available on PATH or set `MAKENSIS` to its full path. The [CI file](../.github/workflows/desktop.yml) pins a portable NSIS archive with its SHA-256. The installer is per-user and uses the current account’s Start menu. It needs the Microsoft WebView2 Runtime. `pnpm smoke` runs the actual installer in an isolated directory with registration disabled, verifies its payload, makes a local MCP request, uninstalls, checks for unrelated file preservation and repeats the protocol test on the extracted portable package.

On macOS the script builds an app bundle, generates the ICNS, signs locally with an ad hoc identity and writes a compressed DMG with an Applications symlink. It verifies the image with `hdiutil`. It is not signed with a Developer ID or notarized. On Linux the script builds a gzip tarball and, with `dpkg-deb`, a Debian package. Run `node scripts/smoke.mjs /path/to/the/executable` on the unpacked target. Inspect notices and shared library requirements on that platform.

The script collects dependency notices, compresses the application and writes a platform-specific SHA-256 manifest. Verify the printed filenames. Archive the source with `git archive --format=zip --prefix=mcp-harbor-desktop/ -o release/source.zip HEAD`. The final aggregate checksum file should cover the packages and source archive and exclude itself.

## Native verification and offline assembly

The [native checks](../.github/workflows/qualify.yml) use read-only repository access on six standard hosted runner labels. Each builds its own package, verifies Go modules, runs `go vet` and the core suite with a temporary OS credential, and checks the 80% statement gate. The protocol check drives `--builtin toolbox` with modern discovery and legacy initialization. The desktop check waits for an encrypted event after the first successful webview render, verifies single-instance handoff and reopens the catalog. These desktop and installer upgrade scripts require an isolated hosted account.

- Windows checks native architecture, required runtime, a path containing spaces and Chinese characters, a conflicting install, payload identity and removal. A separate test verifies Start menu and per-user registration. In the original repository x64 checks out the pinned previous installer, verifies its hash and tests an upgrade as well as the old encrypted catalog. Other repositories and ARM64 exercise reinstallation.
- macOS mounts the DMG read-only, copies the app into a disposable folder, verifies its ad hoc signature, checks the deployment target using either Mach-O version record and launches the copy with a temporary default keychain.
- Linux installs the Debian payload on a disposable runner, checks its WebKit policy and desktop entry, compares the tarball executable, starts the desktop in Xvfb with D-Bus and a temporary keyring, then purges the package. Docker validation uses an image built offline from scratch with only the project’s Toolbox.
- The [client workflow](../.github/workflows/clients.yml) exercises vendor clients without sign-in. It verifies the version-pinned archives before use. The Claude Desktop test checks startup, configuration preservation and recovery. A sign-in dependent session requires separate evidence.

Download only artifacts from successful jobs for the same source tree. Check each GitHub artifact digest before extracting. Compare file hashes to the corresponding build log and platform manifest. Put the ten native files and six manifests in one new directory, for example `build/native-input`. In a clean checkout with the reviewed changes committed, run the following.

```sh
pnpm release:assemble build/native-input
pnpm release:verify release/1.2.0
```

The [assembly script](../scripts/release.mjs) requires every expected filename exactly once in its checksum manifest. It rejects links, missing files, malformed or duplicate lines, a dirty source tree and a pre-existing output directory. It produces a ZIP of tracked source, computes `SHA256SUMS.txt`, rechecks the copied files and verifies the complete set. Keep a reviewed copy of the manifest separately. A matching checksum is only as trustworthy as its source. The script does not fetch, sign, tag or publish.

## Experimental cross-builds

Run `pnpm cross` to produce x64 and ARM64 macOS app zips and Linux Debian packages in `release/`. Limit the targets with `pnpm cross linux-amd64 linux-arm64` or `pnpm cross darwin-arm64 darwin-amd64`. The script uses the [experimental Wails purego backend](https://wails.io/experimental/purego/) with CGO disabled, collects per-target dependency notices, then checks the archive contents, architecture and executable mode. These artifacts are marked `experimental`. Cross-compilation cannot verify desktop startup, system credential access, process controls, tray integration or removal on another operating system.

## Repetition and publication checks

The [read-only client verification workflow](../.github/workflows/clients.yml) runs seven independent workflows 100 times each on a disposable Linux machine. It requires every case to pass exactly 100 times, checks the core with the race detector and verifies all Go packages. The [native workflow](../.github/workflows/qualify.yml) uses the pinned 1.1.0 setup artifact and verifies its hash before an upgrade on Windows x64. The disposable test server issues a fresh temporary home per browser context.

For a maintainer-approved release, pin the final source commit and the tested installers. Verify every checksum, create the release as a draft, compare the full asset list and sizes and only then publish. Test unauthenticated downloads and compare them to the local manifest. [GitHub CLI release creation](https://cli.github.com/manual/gh_release_create) and [draft publication](https://cli.github.com/manual/gh_release_edit) document those operations. Keep release writes separate from builds, tests and pull requests.

## Release review

- Check that `package.json`, `internal/harbor/model.go`, `packaging/windows/winres.json` and release notes agree. Review dependency license files and source attribution. Confirm the final project identity.
- Run the [test matrix](TESTING.md). Require real checks of install, relaunch, tray, client changes, rollback, credential access, interrupted update and uninstall on every claimed platform.
- For refreshed media use `pnpm demo` in a disposable session. Check all frames for identifiers and private paths.
- The general CI workflow builds artifacts on manual dispatch, pull requests and version tags. It has read-only repository permissions and does not create a GitHub Release. Hosted runners can use billable minutes.
- Do not tag, publish, sign with an account, change repository visibility or enable paid resources without owner approval. Obtain signing and notarization evidence before claiming a trusted production package.
- Keep backups and recovery notes. If a regression is confirmed, stop distribution of the affected build, provide a verified replacement and document any data migration. Do not overwrite published checksums silently.
