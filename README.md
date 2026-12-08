# Relay

[![ci](https://github.com/andreiTn/go-relay/actions/workflows/ci.yml/badge.svg)](https://github.com/andreiTn/go-relay/actions/workflows/ci.yml)

**Accept the burst. Answer now. Bill later.**

Relay takes a flood of meter readings over HTTP, parks them on MQTT, and lets a worker store each reading once. When you ask for a statement, it totals one account in SQL, renders a PDF, drops it in a private bucket, and mails a short-lived download link.

```mermaid
flowchart LR
  demo[Demo] --> loadgen[loadgen]
  loadgen --> api[API]
  demo --> api
  api --> mqtt[Mosquitto]
  mqtt --> worker[Worker]
  worker --> pg[(Postgres)]
  worker --> gotenberg[Gotenberg]
  worker --> silo[Silo]
  worker --> mail[Mailpit]
  api --> pg
  api --> silo
  api --> prom[Prometheus]
  prom --> grafana[Grafana]
```

## Stack

| | Piece | Role |
| --- | --- | --- |
| <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/go/go-original.svg" alt="Go" width="28" height="28"> | **Go** | API, worker, loadgen |
| `MQTT` | **Eclipse Mosquitto** | QoS 1 buffer while the worker is down |
| <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/postgresql/postgresql-original.svg" alt="Postgres" width="28" height="28"> | **Postgres 17** | Readings, statements, counters; RLS per account |
| `PDF` | **Gotenberg** | HTML → PDF |
| `S3` | **Silo** | Private S3-compatible PDF store |
| `SMTP` | **Mailpit** | Catches the statement email |
| <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/prometheus/prometheus-original.svg" alt="Prometheus" width="28" height="28"> | **Prometheus** | Scrapes `/metrics` |
| <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/grafana/grafana-original.svg" alt="Grafana" width="28" height="28"> | **Grafana** | Live boards for the same numbers |
| <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/docker/docker-original.svg" alt="Docker" width="28" height="28"> | **Docker Compose** | One laptop deployment |

Price rule on purpose: **units × 5**, integer cents. No framework frontend - one HTML demo page.

## Run

```powershell
copy .env.example .env
# edit .env - set passwords (MinIO needs ≥ 8 chars)

docker compose up -d --build
```

Apply migrations once Postgres is healthy, then set passwords for the RLS roles (`relay_all_accounts` bypasses RLS; `relay_current_account` does not):

```powershell
Get-ChildItem .\migrations\*.sql | Sort-Object Name | ForEach-Object {
  Get-Content $_.FullName | docker compose exec -T postgres psql -U $env:POSTGRES_USER -d $env:POSTGRES_DB
}

docker compose exec -T postgres `
  psql -U $env:POSTGRES_USER -d $env:POSTGRES_DB `
  -c "alter role relay_all_accounts password '$env:RELAY_ALL_ACCOUNTS_PASSWORD'; alter role relay_current_account password '$env:RELAY_CURRENT_ACCOUNT_PASSWORD';"
```

API and worker connect with `DATABASE_URL_ALL_ACCOUNTS` / `DATABASE_URL_CURRENT_ACCOUNT`. Account-scoped writes set `app.current_account` so policies on `meter_readings`, `meter_reading_failures`, and `statements` only expose one account. Prove it after a burst:

```powershell
Get-Content .\data\rls-proof.sql |
  docker compose exec -T -e PGPASSWORD=$env:RELAY_CURRENT_ACCOUNT_PASSWORD postgres `
    psql -U relay_current_account -d $env:POSTGRES_DB
```

Start the burst sender on the host (not in Compose):

```powershell
# load .env into this shell first
go run ./cmd/loadgen
```

| Open | URL |
| --- | --- |
| Demo | http://localhost:8080/demo |
| Mailpit | http://localhost:8025 |
| Grafana | http://localhost:3001 |
| Prometheus | http://localhost:9090 |
| Silo console | http://localhost:9001 |

Keep Grafana visible while you fire a burst - a background tab will lag.
