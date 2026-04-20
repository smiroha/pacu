# pacu

`pacu` is a Telegram bot for saving food expenses and showing grouped totals by day, week, month, or year.

It also ships with Prometheus and Grafana for process CPU and memory usage plus PostgreSQL pool and database stats.

## Commands

- `/add <amount> <title>` saves a food expense for the current user.
- `/summary [day|week|month|year]` shows grouped totals.
- `/help` shows usage.

## Run locally

1. Copy `.env.example` to `.env` and set `TELEGRAM_BOT_TOKEN`.
2. Start the stack:

```bash
docker compose up --build
```

Metrics are available at `http://localhost:8080/metrics`.
Prometheus is available at `http://localhost:9090`.
Grafana is available at `http://localhost:3000`.

## Deploy on Lightsail

This project can run directly on an AWS Lightsail Linux instance with Docker.

1. Install Docker Engine and the Docker Compose plugin on the server.
2. Copy the repository to the server.
3. Copy `.env.example` to `.env` and set at least:
   - `TELEGRAM_BOT_TOKEN`
   - `POSTGRES_PASSWORD`
   - `GRAFANA_ADMIN_USER`
   - `GRAFANA_ADMIN_PASSWORD`
4. Start the production stack:

```bash
docker compose -f docker-compose.prod.yml up --build -d
```

With the production compose file:

- Bot metrics are exposed only on the server at `http://127.0.0.1:8080/metrics`
- Prometheus is exposed only on the server at `http://127.0.0.1:9090`
- Grafana is exposed publicly at `http://<server-ip>:3000`

Open only the Grafana port in the Lightsail firewall. Keep PostgreSQL private; it is not published to the host in production compose.

Recommended for a public server:

- Use strong values for `POSTGRES_PASSWORD` and `GRAFANA_ADMIN_PASSWORD`
- Restrict Grafana access by IP in the Lightsail firewall if possible
- Keep raw Prometheus and `/metrics` bound to `127.0.0.1`

## Data model

The bot stores:

- Telegram `user_id`
- Telegram `chat_id`
- expense `amount`
- expense `title`
- expense `occurred_at`

PostgreSQL schema is created automatically on startup.

## Metrics

- Process metrics: CPU time, resident memory, goroutines, GC, and other Go runtime stats.
- Database metrics:
  - PostgreSQL pool usage
  - total saved food entries
  - current database size in bytes

## Grafana

- Grafana is preprovisioned with a Prometheus datasource.
- A `Pacu Overview` dashboard is loaded automatically on startup.
- Default credentials come from `.env`:
  - `GRAFANA_ADMIN_USER`
  - `GRAFANA_ADMIN_PASSWORD`
