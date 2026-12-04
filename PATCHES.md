# Local changes in this fork

This fork tracks `adeebahmad01/cliproxy-antigravity` and adds two local patch
sets. They are intentionally small so the fork can be rebased onto upstream
easily. Each change is marked with `LOCAL PATCH` in the source.

Model-name mapping (retired Agy slugs → current models) is **not** patched
here: configure it with CLIProxyAPI's native `oauth.model-alias` channel named
after the plugin provider key:

```yaml
oauth:
  model-alias:
    agy:
      - name: gemini-4-hydrogen
        alias: gemini-3.8-flash
```

That applies to every `type: agy` credential, before the request reaches the
plugin. (Per-credential aliases may also be set in the auth file's
`model_aliases` field.)

## 1. Accounts page compatibility with CPAMP / path prefixes (`accounts_page.html`)

- API calls are prefixed with the reverse-proxy base path inferred from the
  page URL (works when CLIProxyAPI is served under e.g. `/cpa`).
- The management-panel link is rewritten under the same base path.
- An explicit `?agy-key=<management key>` query parameter can supply the key.
- Key deobfuscation tries both salt variants (`host` and `host|userAgent`), so
  panels that encrypt with the userAgent (e.g. CPAMP) are readable. The CPA
  native panel keeps working unchanged.

## 2. Print-mode process cap (`concurrency.go`, `config.go`, `plugin.go`, `agy.go`)

- Print mode spawns one `agy -p` process per request (the process exits when
  the turn ends). `max_concurrent_processes` bounds how many may run at once:
  `0` = auto (count of enabled, signed-in agy accounts), `-1` = unlimited,
  `>0` = explicit.
- While saturated, requests are refused with a retryable HTTP 429
  `transient_rate_limit` (`Retry-After` 2s). CLIProxyAPI then cools that
  credential/model and fails over to another provider serving the same model
  name. Refusals are logged as `print-process capacity reached (n/limit busy)`.
- ACP mode is unaffected (resident processes already reuse sessions).

## 3. Nothing else

Upstream behavior, config defaults, and release tooling are unchanged.
