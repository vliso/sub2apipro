# VSVE (`sub2apipro`) Docker Image

Multi-architecture (`linux/amd64`, `linux/arm64`) production container image for **VSVE (`sub2apipro`)** — Unified AI Model API Gateway.

## Quick Pull (GHCR Private Registry)

```bash
# Authenticate once with a GitHub PAT (read:packages)
echo "<GITHUB_PAT>" | docker login ghcr.io -u <your-github-username> --password-stdin

# Pull release tag or latest
docker pull ghcr.io/<your-github-username>/sub2apipro:2.1.0
docker pull ghcr.io/<your-github-username>/sub2apipro:latest
```

## Available Tags

- `2.1.0` — Pinned release version
- `2.1` — Latest patch within 2.1.x
- `2` — Latest minor within 2.x
- `latest` — Latest stable release (recommended for Baota Panel 1-click image updates)

## Health Check & Ports

- Default HTTP port: `8080` (configurable via `SERVER_PORT`)
- Health endpoint: `GET /health` → `{"status":"ok"}`
- Persistent data volume: `/app/data` (stores `config.yaml`, pricing cache, overrides)

## Full Deployment Guide

See `deploy/MANUAL_DEPLOY.md` and `deploy/docker-compose.bt.yml` (Baota Panel) / `deploy/docker-compose.yml`.
