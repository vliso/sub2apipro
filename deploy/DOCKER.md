# VSVE Docker

See [the deployment guide](MANUAL_DEPLOY.md). The default Baota image is ghcr.io/vliso/sub2apipro:latest. For private packages, sign in with docker login ghcr.io and a read-only package token. Verify the published tag or digest before pinning IMAGE_TAG in a standard Compose deployment.

- Baota uses docker-compose.bt.yml, with /data for application files, PostgreSQL and Redis.
- Standard Compose mounts the application directory at /app/data and uses separate database and Redis services.
- The default HTTP port is 8080. Check GET /health after startup.
