# Hosted Zuno (free SaaS)

This directory runs Zuno as a public, multi-tenant hosted service:

- one HTTPS origin for the marketing site, dashboard, and API;
- free signup with organization and session creation;
- per-organization API keys, provider keys, request logs, and usage tracking;
- Postgres, Redis, the ML service, and ContextDrop on a private network;
- no billing, checkout, paid plans, or provider-credit resale.

Zuno is still MIT-licensed and fully self-hostable. This stack is the hosted
deployment, not a separate closed product.

## What gets exposed

Only Caddy publishes ports:

| Port | Purpose |
| --- | --- |
| `80/tcp` | ACME HTTP challenge and HTTP-to-HTTPS redirect |
| `443/tcp` | HTTPS site and API |
| `443/udp` | HTTP/3 |

Postgres, Redis, ContextDrop, the ML service, the gateway, and the web app are
only reachable over the Compose network. Do not add public ports for them.

## Requirements

- A Linux VPS with Docker Engine 24+ and Docker Compose v2.
- 2 vCPU, 4 GB RAM, and 40 GB disk for a small instance.
- The Compose stack uses `pgvector/pgvector:pg16` because semantic-cache
  embeddings are stored as Postgres vectors.
- A DNS `A`/`AAAA` record for `SAAS_DOMAIN` pointing at the server.
- Inbound `80/tcp` and `443/tcp` reachable (and `443/udp` for HTTP/3).
- A valid email address for ACME certificate notices.

## First deploy

```sh
cd deploy/saas
cp env.saas.example .env
```

Edit `.env`:

```dotenv
SAAS_DOMAIN=zuno.example.com
ACME_EMAIL=you@example.com
ENCRYPTION_KEY=<openssl rand -base64 32>
POSTGRES_PASSWORD=<openssl rand -hex 24>
ZUNO_VERSION=2.1.0
```

`ENCRYPTION_KEY` and `POSTGRES_PASSWORD` are required. Keep `POSTGRES_PASSWORD`
URL-safe because it is embedded in `DATABASE_URL`.

Start the stack:

```sh
docker compose -f docker-compose.saas.yml up -d
docker compose -f docker-compose.saas.yml ps
```

Then check:

```sh
curl -fsS https://$SAAS_DOMAIN/health
curl -fsS https://$SAAS_DOMAIN/ready
```

Open `https://$SAAS_DOMAIN`, create the first account, then:

1. Add a provider key on **Providers** (OpenAI, Anthropic, or a compatible
   endpoint), or set platform keys in `.env`.
2. Create a gateway key on **API keys**.
3. Send a test request to `https://$SAAS_DOMAIN/v1/chat/completions`.

Zuno does not include provider credits. Users can bring their own provider
keys; platform-level `OPENAI_API_KEY` / `ANTHROPIC_API_KEY` are optional.

In hosted mode, per-user provider base URLs are rejected so a tenant cannot make
the gateway call internal addresses. Users can use the default OpenAI/Anthropic
endpoints, or a key for the operator-configured `OPENAI_COMPAT_BASE_URL`.
Self-hosted installs can still set arbitrary provider base URLs.

## Why hosted mode is safe by default

Setting `SAAS_MODE=true` in the gateway:

- refuses to start without Postgres, a real `ENCRYPTION_KEY`, and an HTTPS
  `PUBLIC_APP_URL` (Compose derives it from `SAAS_DOMAIN`);
- never falls back to the in-memory store;
- disables the seeded demo organization and demo key;
- forces secure cookies;
- applies signup, login, org, key, and IP rate limits;
- prevents tenants from raising their own request caps;
- caps active API keys per organization and cache retention at 24 hours;
- ignores tenant-supplied provider base URLs to prevent SSRF.

The Compose stack also sets `SEED_DEMO=false`, `TRUST_PROXY=true`, and keeps
ContextDrop private. Caddy terminates TLS and forwards only `/api`, `/v1`,
`/health`, and `/ready` to the gateway.

## Operations

### Logs

```sh
docker compose -f docker-compose.saas.yml logs -f gateway
docker compose -f docker-compose.saas.yml logs -f caddy
```

Caddy access logs are JSON on stdout. The gateway logs request metadata, not
prompt or response bodies.

### Upgrade

Back up first, then change `ZUNO_VERSION` in `.env` and recreate:

```sh
./backup.sh
docker compose -f docker-compose.saas.yml pull
docker compose -f docker-compose.saas.yml up -d
```

The gateway runs embedded SQL migrations on startup. Pin a release tag instead
of `latest` for production.

### Backups

`backup.sh` writes a compressed `pg_dump` into `deploy/saas/backups/` and
removes files older than 14 days:

```sh
chmod +x backup.sh
./backup.sh
```

Schedule it with cron and copy backups off the server:

```cron
17 3 * * * cd /srv/zuno/deploy/saas && ./backup.sh >> /var/log/zuno-backup.log 2>&1
```

Restore:

```sh
gunzip -c backups/zuno-YYYYMMDDTHHMMSSZ.sql.gz \
  | docker compose -f docker-compose.saas.yml exec -T postgres \
      psql -U zuno -d zuno
```

### Firewall

Allow only SSH plus `80/tcp`, `443/tcp`, and `443/udp`. The Compose file does
not publish `5432`, `6379`, `8001`, `8787`, or `8080`.

### Limits

Tune these in `.env`:

| Variable | Default | Purpose |
| --- | --- | --- |
| `SIGNUP_RATE_LIMIT_PER_HOUR` | `5` | Signups per IP per hour |
| `LOGIN_RATE_LIMIT_PER_MIN` | `10` | Login attempts per IP per minute |
| `FREE_RATE_LIMIT_ORG_PER_MIN` | `120` | Default org request limit |
| `FREE_RATE_LIMIT_KEY_PER_MIN` | `60` | Default API-key limit |
| `FREE_RATE_LIMIT_IP_PER_MIN` | `60` | Default caller-IP limit |
| `MAX_API_KEYS_PER_ORG` | `5` | Active keys per organization |

These are free-tier abuse controls, not billing.

## Current limitations

- Single-node deployment. For multiple gateway replicas, move Postgres and
  Redis to managed services and run the stateless containers behind a shared
  load balancer.
- Email verification and password reset are not implemented yet. Signup is
  rate-limited, but the operator should add an email provider before opening a
  large public instance.
- The standalone ContextDrop dashboard is not exposed. Compression telemetry
  is available through the Zuno dashboard and gateway headers.
- The operator is responsible for the public terms of service, privacy notice,
  abuse handling, and any provider-key custody obligations.
