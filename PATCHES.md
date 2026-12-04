# Local changes in this fork

This fork tracks `adeebahmad01/cliproxy-antigravity` and adds three local
patch sets. They are intentionally small so the fork can be rebased onto
upstream easily. Each change is marked with `LOCAL PATCH` in the source.

## 1. Config-driven model aliases (`config.go`, `agy.go`)

- New plugin config option `model_aliases`, a nested YAML map from the
  client-requested model name to the model sent to `agy`:

  ```yaml
  model_aliases:
    gemini-3.8-flash: gemini-4-hydrogen
  ```

- Applied in `resolveNativeModelWithDiscovery` **before** catalog lookup, so a
  stale `agy models` listing cannot override the redirect.
- Optional diagnostics: set `AGY_PLUGIN_MODEL_DEBUG=1` in the CLIProxyAPI
  process environment to append `request=… clean=… resolved=…` lines to
  `/tmp/agy-plugin-model-debug.log`.

Use this instead of hard-coding retired model names, so future model changes
only require editing the CLIProxyAPI `config.yaml`.

## 2. Accounts page compatibility with CPAMP / path prefixes (`accounts_page.html`)

- API calls are prefixed with the reverse-proxy base path inferred from the
  page URL (works when CLIProxyAPI is served under e.g. `/cpa`).
- The management-panel link is rewritten under the same base path.
- An explicit `?agy-key=<management key>` query parameter can supply the key.
- Key deobfuscation tries both salt variants (`host` and `host|userAgent`), so
  panels that encrypt with the userAgent (e.g. CPAMP) are readable. The CPA
  native panel keeps working unchanged.

## 3. Print-mode process cap (`concurrency.go`, `config.go`, `plugin.go`, `agy.go`)

- Print mode spawns one `agy -p` process per request (the process exits when
  the turn ends). `max_concurrent_processes` bounds how many may run at once:
  `0` = auto (count of enabled, signed-in agy accounts), `-1` = unlimited,
  `>0` = explicit.
- While saturated, requests are refused with a retryable HTTP 429
  `transient_rate_limit` (`Retry-After` 2s). CLIProxyAPI then cools that
  credential/model and fails over to another provider serving the same model
  name. Refusals are logged as `print-process capacity reached (n/limit busy)`.
- ACP mode is unaffected (resident processes already reuse sessions).

## 4. Nothing else

Upstream behavior, config defaults, and release tooling are unchanged.
