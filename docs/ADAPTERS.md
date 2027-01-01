# Client adapter guide

Harbor targets per-user settings on the computer where it runs. Paths below are relative to the user’s home directory unless a variable is shown. `CONFIG` means `%APPDATA%`, `~/Library/Application Support` or the XDG user configuration directory. Actual paths and additions appear before a write. A matching binary, configuration directory or file is a detection hint, not proof that a particular client version is installed.

| Target | File | Representation | Transports |
| --- | --- | --- | --- |
| [OpenAI Codex](https://developers.openai.com/codex/mcp) | `$CODEX_HOME/config.toml` or `.codex/config.toml` | TOML `mcp_servers` | stdio, HTTP |
| [Claude Desktop](https://support.claude.com/en/articles/10949351-getting-started-with-local-mcp-servers-on-claude-desktop) | `CONFIG/Claude/claude_desktop_config.json` | JSON `mcpServers` | stdio |
| [Claude Code](https://code.claude.com/docs/en/mcp) | `.claude.json` or `$CLAUDE_CONFIG_DIR/.claude.json` | JSON `mcpServers` with `type` | stdio, HTTP, SSE |
| [Cursor](https://cursor.com/docs/context/mcp) | `.cursor/mcp.json` | JSON `mcpServers` with `command` or `url` | stdio, HTTP, SSE |
| [VS Code Copilot](https://code.visualstudio.com/docs/agents/reference/mcp-configuration) | `$COPILOT_HOME/mcp-config.json` or `.copilot/mcp-config.json` | JSON `mcpServers` with `type` and `tools` | stdio, HTTP, SSE |
| [VS Code Local](https://code.visualstudio.com/docs/agents/reference/mcp-configuration) | `CONFIG/Code/User/mcp.json` | JSONC `servers` with `type` | stdio, HTTP, SSE |
| [Gemini CLI](https://geminicli.com/docs/tools/mcp-server/) | `.gemini/settings.json` | JSON `mcpServers` with `httpUrl` for HTTP or `url` plus `type: "sse"` for SSE | stdio, HTTP, SSE |

HTTP here means Streamable HTTP. [VS Code Local](https://code.visualstudio.com/docs/agents/reference/mcp-configuration) stores both remote variants as `type: "http"` and uses negotiation for older servers. This matches the output of the editor CLI. Its legacy Local harness is scheduled for retirement in February 2027. Check the upstream documentation before writing that file. Copilot uses a separate SSE type. Cursor selects its URL transport. Select the VS Code target used by your harness. Registering the same server in both can create duplicates. Copilot’s `["*"]` makes the server’s advertised tools visible. Review client tool permissions separately. Check the actual generated paths for alternate user data roots, managed devices and non-default profiles. Project-level integration, OAuth enrollment, remote workspaces and enterprise policies are outside this file adapter.

## Add an adapter

1. Link the current vendor documentation. Record its user file location per platform, root object, field names and supported transports. Specify whether the client can execute processes and how it handles credentials.
2. Return an `Adapter` from `extraAdapters(home, config)` in `internal/harbor/extensions.go`. Assign a unique identifier, localized display name as needed, absolute file path, root key, format, supported transports and optional CLI or marker paths. The renderer can select an ID only. Never accept output paths from the renderer.
3. For a supported shape use the built-in converter. Use `Convert` for a genuinely different shape. Its argument is a sanitized server. Reject unsupported protected fields and managed packages unless you use a safe launcher. Never substitute placeholder credentials and claim success.
4. Exercise the same read, merge, preview, backup and undo flow. Add tests with temporary homes for empty, malformed, duplicate-key, conflicting, commented, BOM and CRLF documents. Include an unknown field with a large number, a stale edit and a repeated apply. Verify byte-for-byte restoration.
5. Add the client name and visual shorthand to `src/Clients.tsx` and `src/Settings.tsx`, then update this table and both READMEs with the verification boundary.

## Transaction rules

`Hub.Sync` with an empty token computes a preview. It parses every target, constructs only missing entries, verifies the resulting value and preservation of unrelated data, and derives a token from the revision, targets and file contents. A nonempty token re-plans before committing. A changed target or different same-name entry blocks the batch. The backup is encrypted before any write.

Replacement writes a sibling temporary file, syncs and rechecks the destination, then renames it or creates a new file without replacing an existing one. If a later write fails, earlier changes are reversed in reverse order. Restoration requires the exact post-write hash. Multi-file changes cannot be globally atomic across a power loss or another writer. Report potential partial completion and keep backups available.

Local servers with protected variables or managed packages use the installed executable and `--launch <id>`. Built-ins use `--builtin <kind>`. Direct commands without variables are written as command and arguments. Remote endpoints with protected headers are blocked for sync. A user can still use them in Harbor. Support for a client’s secure reference mechanism needs explicit testing before enabling it.

## Recovery after client edits

Use **Clients → Backups**. Exact restoration is available while the on-disk hash matches. If a client writes settings after sync, **Review removal** computes the specific keys Harbor introduced. It verifies that every entry still has the same meaning. JSON and JSONC edits preserve unrelated comments and values. TOML requires the unique original block to remain intact. Deleting edited entries, choosing paths from the renderer or bypassing the second read is disallowed.

An approval is bound to the before and after hashes, mode, path and backup. Harbor stores a new encrypted backup before removing those entries. It can restore that latest revision exactly if the file has stayed unchanged. When an entry was edited, review it with the client’s own tools. Never replace the entire file to resolve that conflict.

See [interoperability evidence](TESTING.md), [real client tests](../internal/harbor/interop_test.go) and [recovery cases](../internal/harbor/detach_test.go). A successful client configuration read establishes file compatibility only. Sign-in, model access, workspace trust and individual tool consent remain under the client’s control.
