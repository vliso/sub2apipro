#!/bin/sh
set -e

export PATH="/usr/libexec/postgresql17:/usr/local/bin:/usr/bin:/bin:${PATH}"

# =============================================================================
# VSVE (sub2apipro) Smart All-in-One Container Entrypoint
# =============================================================================
# Default mode (zero-config, magpie-style):
#   - Single mounted volume: /data (stores app data, secrets, PostgreSQL, Redis)
#   - Auto-generates & persists JWT_SECRET, TOTP_ENCRYPTION_KEY, POSTGRES_PASSWORD
#     in /data/app/.secrets on first run (back up the mounted volume)
#   - Starts embedded PostgreSQL 17 & Redis on 127.0.0.1 automatically
#   - Gracefully shuts down app -> Redis -> PostgreSQL on SIGTERM/SIGINT
#
# External DB/Redis mode (enterprise/cluster):
#   - Set DATABASE_HOST to skip embedded PostgreSQL and use your external PG
#   - Set REDIS_HOST to skip embedded Redis and use your external Redis
# =============================================================================

# Compatibility: if the first arg looks like a flag (e.g. --version, --help),
# prepend the default binary and run directly without starting databases.
if [ "${1#-}" != "$1" ]; then
    set -- /app/sub2apipro "$@"
fi

# Fast-path for non-server invocations (e.g. --version, --help, /bin/sh)
case "${1:-}" in
    /app/sub2apipro|/app/sub2api)
        if [ "$#" -gt 1 ]; then
            if [ "$(id -u)" = "0" ]; then
                exec su-exec sub2api "$@"
            fi
            exec "$@"
        fi
        ;;
    *)
        if [ "$(id -u)" = "0" ]; then
            exec su-exec sub2api "$@"
        fi
        exec "$@"
        ;;
esac

# Ensure root for initializing embedded services & fixing host bind-mount ownership
if [ "$(id -u)" != "0" ]; then
    exec "$@"
fi

DATA_ROOT="${VSVE_DATA_ROOT:-/data}"
APP_DATA_DIR="${DATA_ROOT}/app"
PG_DATA_DIR="${DATA_ROOT}/postgres"
REDIS_DATA_DIR="${DATA_ROOT}/redis"

mkdir -p "${APP_DATA_DIR}" "${PG_DATA_DIR}" "${REDIS_DATA_DIR}" /run/postgresql

# Preserve the legacy external-DB Compose volume, including an empty mount.
if [ -d /app/data ] && [ ! -L /app/data ]; then
    if grep -q ' /app/data ' /proc/self/mountinfo || [ -n "$(ls -A /app/data)" ]; then
        APP_DATA_DIR=/app/data
    else
        rmdir /app/data
        ln -s "${APP_DATA_DIR}" /app/data
    fi
fi

chown -R sub2api:sub2api "${APP_DATA_DIR}" "${REDIS_DATA_DIR}" 2>/dev/null || true
chown -R postgres:postgres "${PG_DATA_DIR}" /run/postgresql 2>/dev/null || true
chmod 700 "${PG_DATA_DIR}" 2>/dev/null || true

# -----------------------------------------------------------------------------
# 1. Auto-generate & persist secrets on first boot (zero manual openssl needed)
# -----------------------------------------------------------------------------
# Store secrets owned by root:root 0600 and parse strictly as KEY=VALUE instead
# of shell sourcing so an unprivileged sub2api process can never escalate to root.
SECRETS_FILE="${APP_DATA_DIR}/.secrets"
if [ ! -f "${SECRETS_FILE}" ]; then
    echo "[vsve-init] First run detected: generating persistent secrets in ${SECRETS_FILE}"
    GEN_JWT="$(openssl rand -hex 32)"
    GEN_TOTP="$(openssl rand -hex 32)"
    GEN_PG_PASS="$(openssl rand -hex 24)"
    umask 077
    cat > "${SECRETS_FILE}" <<EOF
AUTO_JWT_SECRET=${GEN_JWT}
AUTO_TOTP_ENCRYPTION_KEY=${GEN_TOTP}
AUTO_POSTGRES_PASSWORD=${GEN_PG_PASS}
EOF
    umask 022
fi
chown root:root "${SECRETS_FILE}" 2>/dev/null || true
chmod 600 "${SECRETS_FILE}"

# Strictly read whitelisted KEY=VALUE pairs without executing shell code.
while IFS='=' read -r secret_key secret_val; do
    secret_val="$(printf '%s' "${secret_val}" | tr -d '\r')"
    case "${secret_key}" in
        AUTO_JWT_SECRET|AUTO_TOTP_ENCRYPTION_KEY|AUTO_POSTGRES_PASSWORD)
            case "${secret_val}" in
                ''|*[!A-Za-z0-9_.-]*)
                    echo "[vsve-init] Ignoring malformed value for ${secret_key} in ${SECRETS_FILE}" >&2
                    continue
                    ;;
            esac
            case "${secret_key}" in
                AUTO_JWT_SECRET) AUTO_JWT_SECRET="${secret_val}" ;;
                AUTO_TOTP_ENCRYPTION_KEY) AUTO_TOTP_ENCRYPTION_KEY="${secret_val}" ;;
                AUTO_POSTGRES_PASSWORD) AUTO_POSTGRES_PASSWORD="${secret_val}" ;;
            esac
            ;;
    esac
done < "${SECRETS_FILE}"

export DATA_DIR="${DATA_DIR:-${APP_DATA_DIR}}"
export AUTO_SETUP="${AUTO_SETUP:-true}"
export SERVER_HOST="${SERVER_HOST:-0.0.0.0}"
export SERVER_PORT="${SERVER_PORT:-8080}"
export SERVER_MODE="${SERVER_MODE:-release}"
export RUN_MODE="${RUN_MODE:-standard}"
export TZ="${TZ:-Asia/Shanghai}"
export JWT_SECRET="${JWT_SECRET:-${AUTO_JWT_SECRET}}"
export TOTP_ENCRYPTION_KEY="${TOTP_ENCRYPTION_KEY:-${AUTO_TOTP_ENCRYPTION_KEY}}"
export SECURITY_URL_ALLOWLIST_ENABLED="${SECURITY_URL_ALLOWLIST_ENABLED:-true}"
export SECURITY_URL_ALLOWLIST_ALLOW_INSECURE_HTTP="${SECURITY_URL_ALLOWLIST_ALLOW_INSECURE_HTTP:-false}"
export SECURITY_URL_ALLOWLIST_ALLOW_PRIVATE_HOSTS="${SECURITY_URL_ALLOWLIST_ALLOW_PRIVATE_HOSTS:-false}"

EMBEDDED_PG_STARTED=0
EMBEDDED_REDIS_STARTED=0
APP_PID=""

# -----------------------------------------------------------------------------
# 2. Start embedded PostgreSQL if DATABASE_HOST is not explicitly provided
# -----------------------------------------------------------------------------
if [ -z "${DATABASE_HOST:-}" ]; then
    PG_USER="${POSTGRES_USER:-sub2apipro}"
    PG_DB="${POSTGRES_DB:-sub2apipro}"
    PG_PASS="${POSTGRES_PASSWORD:-${AUTO_POSTGRES_PASSWORD}}"

    if [ ! -s "${PG_DATA_DIR}/PG_VERSION" ]; then
        echo "[vsve-init] Initializing embedded PostgreSQL database in ${PG_DATA_DIR}..."
        su-exec postgres initdb \
            -D "${PG_DATA_DIR}" \
            --encoding=UTF8 \
            --locale=C \
            --username=postgres \
            --auth-local=trust \
            --auth-host=scram-sha-256 >/dev/null

        cat >> "${PG_DATA_DIR}/postgresql.conf" <<EOF

# VSVE All-in-One tuning
listen_addresses = '127.0.0.1'
port = 5432
max_connections = ${POSTGRES_MAX_CONNECTIONS:-200}
shared_buffers = ${POSTGRES_SHARED_BUFFERS:-128MB}
effective_cache_size = ${POSTGRES_EFFECTIVE_CACHE_SIZE:-1GB}
maintenance_work_mem = ${POSTGRES_MAINTENANCE_WORK_MEM:-64MB}
log_timezone = '${TZ}'
timezone = '${TZ}'
EOF
    fi

    echo "[vsve-init] Starting embedded PostgreSQL..."
    su-exec postgres pg_ctl \
        -D "${PG_DATA_DIR}" \
        -o "-k /run/postgresql -h 127.0.0.1 -p 5432" \
        -l "${PG_DATA_DIR}/postgres.log" \
        -w start >/dev/null
    EMBEDDED_PG_STARTED=1

    # Validate PostgreSQL identifiers and parameterize credentials via psql -v
    # + format(%I, %L) to prevent SQL injection or crashes on special characters.
    case "${PG_USER}" in
        ''|*[!A-Za-z0-9_-]*)
            echo "[vsve-init] Invalid POSTGRES_USER identifier: must match [A-Za-z0-9_-]+" >&2
            exit 1
            ;;
    esac
    case "${PG_DB}" in
        ''|*[!A-Za-z0-9_-]*)
            echo "[vsve-init] Invalid POSTGRES_DB identifier: must match [A-Za-z0-9_-]+" >&2
            exit 1
            ;;
    esac

    # Ensure role and database exist over local Unix socket (auth-local=trust)
    su-exec postgres psql -h /run/postgresql -p 5432 -U postgres -v ON_ERROR_STOP=1 \
        -v pg_user="${PG_USER}" -v pg_pass="${PG_PASS}" <<'SQL' >/dev/null
SELECT set_config('vsve.pg_user', :'pg_user', false);
SELECT set_config('vsve.pg_pass', :'pg_pass', false);
DO $$
DECLARE
  v_user text := current_setting('vsve.pg_user');
  v_pass text := current_setting('vsve.pg_pass');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = v_user) THEN
    EXECUTE format('CREATE ROLE %I LOGIN PASSWORD %L', v_user, v_pass);
  ELSE
    EXECUTE format('ALTER ROLE %I WITH LOGIN PASSWORD %L', v_user, v_pass);
  END IF;
END
$$;
SQL

    if ! su-exec postgres psql -h /run/postgresql -p 5432 -U postgres -v ON_ERROR_STOP=1 \
        -v pg_db="${PG_DB}" -tAc "SELECT 1 FROM pg_database WHERE datname = :'pg_db'" | grep -q 1; then
        su-exec postgres createdb -h /run/postgresql -p 5432 -U postgres -O "${PG_USER}" -- "${PG_DB}"
    fi

    export DATABASE_HOST="127.0.0.1"
    export DATABASE_PORT="5432"
    export DATABASE_USER="${PG_USER}"
    export DATABASE_PASSWORD="${PG_PASS}"
    export DATABASE_DBNAME="${PG_DB}"
    export DATABASE_SSLMODE="disable"
fi

# -----------------------------------------------------------------------------
# 3. Start embedded Redis if REDIS_HOST is not explicitly provided
# -----------------------------------------------------------------------------
if [ -z "${REDIS_HOST:-}" ]; then
    echo "[vsve-init] Starting embedded Redis..."
    su-exec sub2api redis-server \
        --bind 127.0.0.1 \
        --port 6379 \
        --dir "${REDIS_DATA_DIR}" \
        --appendonly yes \
        --appendfsync everysec \
        --save 60 1 \
        --daemonize yes \
        --pidfile /tmp/redis.pid \
        --logfile "${REDIS_DATA_DIR}/redis.log"
    EMBEDDED_REDIS_STARTED=1

    redis_ready=0
    i=0
    while [ "$i" -lt 30 ]; do
        if redis-cli -h 127.0.0.1 -p 6379 ping 2>/dev/null | grep -q PONG; then
            redis_ready=1
            break
        fi
        i=$((i + 1))
        sleep 0.5
    done

    if [ "$redis_ready" -ne 1 ]; then
        echo "[vsve-init] Embedded Redis did not become ready within 15 seconds." >&2
        if [ -f /tmp/redis.pid ]; then
            redis_pid="$(cat /tmp/redis.pid 2>/dev/null || true)"
            if [ -n "$redis_pid" ]; then
                kill "$redis_pid" 2>/dev/null || true
            fi
        fi
        if [ "${EMBEDDED_PG_STARTED}" = "1" ]; then
            su-exec postgres pg_ctl -D "${PG_DATA_DIR}" -m fast -w stop >/dev/null 2>&1 || true
        fi
        exit 1
    fi

    export REDIS_HOST="127.0.0.1"
    export REDIS_PORT="6379"
    export REDIS_DB="${REDIS_DB:-0}"
fi

# -----------------------------------------------------------------------------
# 4. Graceful shutdown handler (prevents DB/Redis corruption on container stop)
# -----------------------------------------------------------------------------
cleanup() {
    echo "[vsve-init] Caught shutdown signal, stopping services gracefully..."
    if [ -n "${APP_PID}" ] && kill -0 "${APP_PID}" 2>/dev/null; then
        kill -TERM "${APP_PID}" 2>/dev/null || true
        wait "${APP_PID}" 2>/dev/null || true
    fi
    if [ "${EMBEDDED_REDIS_STARTED}" = "1" ]; then
        redis-cli -h 127.0.0.1 -p 6379 shutdown save 2>/dev/null || true
    fi
    if [ "${EMBEDDED_PG_STARTED}" = "1" ]; then
        su-exec postgres pg_ctl -D "${PG_DATA_DIR}" -m fast -w stop >/dev/null 2>&1 || true
    fi
    echo "[vsve-init] Shutdown complete."
}

trap 'cleanup; exit 0' TERM INT QUIT

# If no embedded services were started (external DB + Redis mode), simply exec
if [ "${EMBEDDED_PG_STARTED}" = "0" ] && [ "${EMBEDDED_REDIS_STARTED}" = "0" ]; then
    exec su-exec sub2api "$@"
fi

# Otherwise supervise the application so trap can cleanly flush Redis & Postgres
su-exec sub2api "$@" &
APP_PID=$!
wait "${APP_PID}"
EXIT_CODE=$?
cleanup
exit "${EXIT_CODE}"
