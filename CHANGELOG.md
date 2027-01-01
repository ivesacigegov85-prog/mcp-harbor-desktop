# Changelog

## 0.3.0 preview · 2027-01-01

First integrated build. The numbered milestones below describe the work combined in this preview. They are not claims of previous public releases.

### Local management

- Desktop UI with a local SQLite catalog, OS-protected storage, Chinese and English, themes, tray preferences and keyboard navigation.
- User-managed commands and public or authenticated remote endpoints. Real MCP stdio, Streamable HTTP and legacy SSE sessions.
- Three bundled offline MCP utilities, lifecycle controls, groups, favorites, tags, batch actions and searchable local events.

### Discovery and clients

- Official Registry search, bounded repository-star ranking, metadata lookup and cached results with provenance.
- Approval-bound package plans for npm, Python wheels and tagged Docker images. Managed package updates and reinstall flow.
- Seven file targets across six AI clients. Additive previews, encrypted backups, stale-file detection, rollback and isolated client tests.

### Diagnostics and migration

- MCP Doctor, reconnection guidance, periodic checks, process metrics and a schema-aware Playground with confirmation.
- Profiles, encrypted snapshots, secret-free variable migration and return to an earlier configuration that passed the protocol check.
- Windows x64 installer and portable archive. Experimental cross-builds for macOS and Debian-family Linux on x64 and ARM64. Native macOS and Linux validation is pending.
- The refreshed preview narrows Tailwind's file scan to renderer sources, verifies matching build assets from an extracted checkout and adds a Python wheel installation test. Use the checksums supplied alongside each build.

See [verification evidence](docs/TESTING.md) for actual coverage and exclusions.
