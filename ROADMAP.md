# Roadmap

## Implemented in the 0.3.0 preview

- [x] **0.1** Local management, protocol checks, logs and initial client adapters.
- [x] **0.2** Discovery, confirmed installation, multi-client plans, backups and restore.
- [x] **0.3** Doctor, Playground, profiles, migration, monitoring and rollback.
- [x] Early 1.0 work includes desktop packaging scripts, a bilingual UI and compile-time extension points.

## Before 1.0

- [ ] Verify installation, upgrades, tray recovery, credential access and uninstall on Windows 11, macOS and Linux, including common non-English home paths and clean machines.
- [ ] Exercise every client version with a separate disposable client account. Validate VS Code’s two configuration targets and avoid double registration.
- [ ] Validate managed installs with live publisher packages across Node, Python, uv and Docker. Add better handling for PyPI version constraints, CPU architecture and Docker digests.
- [ ] Add authenticated remote interoperability where the client offers a secure secret reference. Evaluate OAuth separately with explicit user consent.
- [ ] Test slow servers, process descendants and interrupted multi-file writes. Add explicit recovery for abandoned package directories and interrupted upgrades.
- [ ] Review accessibility, dependency notices, translation coverage, performance and the extension compatibility contract.
- [ ] Confirm the brand and distribution rights. Obtain approval before signing, notarization, paid resources, account changes or publication.

A platform stays marked unverified until there is evidence from that platform. The project will keep local management usable without an account.
