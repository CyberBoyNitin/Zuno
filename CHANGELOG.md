# Changelog

## 2.1.0 — Hosted SaaS foundation

- Added `deploy/saas/`: Caddy automatic HTTPS, private Postgres/Redis/ML/
  ContextDrop, same-origin `/api` and `/v1` routing, backups, and a deployment
  guide. The hosted service is free, with no billing or paid plans.
- Compose stacks now use `pgvector/pgvector:pg16`, matching the schema's
  `vector` extension required by the semantic cache.
- Added `SAAS_MODE`: requires Postgres, a real `ENCRYPTION_KEY`, and an HTTPS
  `PUBLIC_APP_URL`; disables the demo tenant, refuses memory fallback, forces
  secure cookies, and applies hosted signup defaults.
- Added signup/login rate limiting, case-insensitive email normalization, email
  validation, per-IP signup windows, and an active-API-key cap per organization.
- Added free-tier defaults for org/key/IP request limits and configurable abuse
  controls. Hosted organizations cannot raise their own request caps.
- Added hosted safety controls: user-supplied provider base URLs are rejected
  and stored base URLs are ignored in SaaS mode to prevent SSRF. When an
  organization has no stored key, the operator's platform provider key is used.
- Exact-match responses are cached in Redis. Semantic caching is opt-in; only
  then are response bodies and embeddings written to Postgres. Hosted cache
  TTLs are capped at 24 hours, and the gateway purges expired cache rows hourly.
- The web app now supports same-origin API calls in hosted mode; local
  development and Docker still resolve `:8080` from the web on `:3000`.
- Added Terms and Privacy pages, signup acceptance links, and a hosted-mode
  gate for the landing live demo.
- Added `/site-config` for runtime hosted-state detection and a signup CTA in
  place of the self-hosted demo console.
- Caddy overwrites client forwarding headers so IP rate limits cannot be
  spoofed. The SaaS Compose stack uses bounded Docker log rotation.

## 2.0.0 — Renamed to Zuno

- Renamed the product, gateway, dashboard, CLI, installer, Compose stack,
  Docker images, environment variables, Go module, and docs to Zuno.
- Breaking: use `ZUNO_*` environment variables, the
  `github.com/CyberBoyNitin/Zuno/apps/gateway` module path,
  `ghcr.io/.../zuno-*` images, the `zuno` Postgres database/user, and the
  `zuno_session` browser cookie. Existing Compose data volumes need the `zuno`
  role/database or a fresh volume.
- The release workflow now publishes the embedded ContextDrop image as
  `zuno-contextdrop` alongside the gateway, ML service, and web images.

## Combined stack (unreleased)

- Embedded ContextDrop at `apps/contextdrop`: deterministic core, CLI, stdio
  MCP server, loopback API, and local dashboard. The standalone project keeps
  its own history and license (Apache-2.0).
- Gateway automatically compresses eligible `tool` messages through the
  ContextDrop API before PII detection, caching, routing, and provider calls.
  Fail-open with a circuit breaker; preservation checks are mandatory.
- Added `request_compression` telemetry (`infra/migrations/003_contextdrop.sql`),
  `GET /api/context`, and a Dashboard **Context** page.
- Added `X-ContextDrop-*` response headers exposing measured savings.
- Added a universal harness installer (`scripts/integrate.py`) for OpenCode,
  Codex, Claude Code, Claude Desktop, Cursor, Gemini CLI, and Windsurf, with
  backups, managed instruction blocks, and idempotent updates.
- Added a combined launcher (`scripts/zuno.py`) with `up`, `down`,
  `status`, `doctor`, and `install`, plus `scripts/smoke_test.py`.
- Bind the gateway to `127.0.0.1` by default (`BIND_ADDR`); Docker Compose sets
  `0.0.0.0` explicitly. ContextDrop supports a container-only non-loopback
  bind flag while remaining loopback-only by default.
- Compose now includes a ContextDrop service with a loopback-only host port.
- `--set-default` in the installer makes Zuno the default model for a
  harness (OpenCode `model`/`small_model`, Codex `model_provider`/`model`).
  Gateway passes `stream_options`, `store`, `top_p`, and penalty parameters
  through to OpenAI-compatible providers, and streaming responses now end with
  a `finish_reason` chunk before `[DONE]`.
- Launcher can start the configured OmniRoute upstream (`--with-upstream`) and
  checks upstream health in `doctor`.
