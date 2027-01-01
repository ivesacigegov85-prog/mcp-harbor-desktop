# Extension guide

1.0 uses reviewed, source-level extensions compiled into the desktop app. There is no executable plugin loader and no remote JavaScript. Add tests, rebuild, run the quality gates and document trust boundaries for each contribution. Interfaces may evolve before 1.0.

## Adapters and converters

Follow [ADAPTERS.md](ADAPTERS.md). Add an adapter through `extraAdapters`. Its optional `Convert` callback receives a server with protected values removed. Convert only supported fields. Return an explicit error for unknown semantics and unsupported transports. Use the shared transaction path for all disk writes. No converter should invoke a shell or access OS credentials.

## Registry

Implement `Registry.Search(ctx context.Context, query, cursor string) (Page, error)` in `internal/harbor` and register a stable ID in `Registries()`. The UI requests the ID list through `sources` and displays the source on search results and details.

- Confirm the provider allows discovery and link its API terms. Use a fixed HTTPS origin, a timeout, size limits and an accurate user agent. A request must be tied to an explicit discovery action.
- Set `Source`, `Link`, `Fetched`, `Items` and the optional next cursor. Preserve the upstream version and canonical identity. Do not infer downloads or ratings. Leave unavailable metadata empty. Reject secret-bearing URLs and unsolicited install flags.
- Use tests for pagination, malformed data, rate limits, cache fallback and invalid upstream identity. Popularity is a separate bounded sample using observed GitHub stars. Keep new sources out of that comparison until their matching rules are reviewed.

## Templates

`src/extensions.ts` includes a working remote template for [OpenAI Docs](https://developers.openai.com/learn/docs-mcp). Add a `Template` with a clean `Server` draft, a link to the publisher’s instructions and bilingual copy. Prefer a URL with no query or credentials. For packages include the exact kind, name and version, the required variable names and a publisher source. Never include secrets or generate a one-line shell installer. The ordinary editor and approval screens must still run. Use the existing three offline servers as examples for a bundled stdio implementation.

## Localization

The application calls `t(Chinese, English)`. Additional packs go into `translations` in `src/extensions.ts` with a short language tag, native display name and an English-to-translated message dictionary. An absent message falls back to English. A minimal example for development follows.

```ts
translations.fr = {
  label: 'Français',
  messages: { Overview: 'Vue d’ensemble', Discover: 'Découvrir', Settings: 'Paramètres' },
}
```

The settings page enumerates contributed languages. String construction with dynamic numbers needs a proper localizable template before adding those translations. Test layout expansion, tooltips, assistive labels and confirmations. The native tray is currently Chinese or English and follows the setting at application start. Do not claim an additional language is complete based on the example dictionary alone.
