# VSVE Docker

See [the deployment guide](MANUAL_DEPLOY.md). The Baota template uses the pinned image `ghcr.io/vliso/sub2apipro:0.2.34`. For private packages, sign in with docker login ghcr.io and a read-only package token. Replace the tag only after verifying the published version or digest.

- Baota uses docker-compose.bt.yml, with /data for application files, PostgreSQL and Redis.
- Standard Compose mounts the application directory at /app/data and uses separate database and Redis services.
- The default HTTP port is 8080. Check GET /health after startup.
