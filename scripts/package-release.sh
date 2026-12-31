#!/usr/bin/env bash
set -euo pipefail

# =============================================================================
# VSVE (sub2apipro) Release Packaging Script
# =============================================================================
# Builds and packages all deployment archives + clean source archives + SHA-256
# checksums for local release or GitHub Actions publication.
#
# Usage:
#   bash scripts/package-release.sh [--version VERSION] [--output DIR] [--only-bundles] [--skip-frontend]
# =============================================================================

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VERSION="$(tr -d '[:space:]' < "${ROOT_DIR}/backend/cmd/server/VERSION")"
OUTPUT_DIR=""
ONLY_BUNDLES=false
SKIP_FRONTEND=false
UPDATE_REPO="${UPDATE_GITHUB_REPO:-}"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --version)
      VERSION="$2"
      shift 2
      ;;
    --output)
      OUTPUT_DIR="$2"
      shift 2
      ;;
    --only-bundles)
      ONLY_BUNDLES=true
      shift
      ;;
    --skip-frontend)
      SKIP_FRONTEND=true
      shift
      ;;
    --update-repo)
      UPDATE_REPO="$2"
      shift 2
      ;;
    *)
      echo "Unknown argument: $1" >&2
      exit 1
      ;;
  esac
done

PROJECT="sub2apipro"
if [[ -z "${OUTPUT_DIR}" ]]; then
  OUTPUT_DIR="${ROOT_DIR}/release/v${VERSION}"
fi
mkdir -p "${OUTPUT_DIR}"
OUTPUT_DIR="$(cd "${OUTPUT_DIR}" && pwd)"

COMMIT="$(git -C "${ROOT_DIR}" rev-parse --short HEAD 2>/dev/null || echo "release")"
BUILD_DATE="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

STAGE_ROOT="$(mktemp -d "${TMPDIR:-/tmp}/${PROJECT}-release-XXXXXX")"
trap 'rm -rf "${STAGE_ROOT}"' EXIT

echo "==> Packaging ${PROJECT} v${VERSION} (commit=${COMMIT}, date=${BUILD_DATE})"
echo "==> Output directory: ${OUTPUT_DIR}"

# -----------------------------------------------------------------------------
# 1. Build embedded frontend + cross-platform single binaries (unless --only-bundles)
# -----------------------------------------------------------------------------
if [[ "${ONLY_BUNDLES}" != true ]]; then
  if [[ "${SKIP_FRONTEND}" != true ]]; then
    echo "==> Building embedded frontend..."
    pnpm --dir "${ROOT_DIR}/frontend" run build
  fi

  TARGETS=(
    "linux:amd64:tar.gz"
    "linux:arm64:tar.gz"
    "darwin:arm64:tar.gz"
    "windows:amd64:zip"
  )

  for entry in "${TARGETS[@]}"; do
    IFS=':' read -r goos goarch fmt <<< "${entry}"
    bin_name="${PROJECT}"
    if [[ "${goos}" == "windows" ]]; then
      bin_name="${PROJECT}.exe"
    fi

    pkg_dir="${STAGE_ROOT}/${PROJECT}_${VERSION}_${goos}_${goarch}"
    mkdir -p "${pkg_dir}/deploy/baota" "${pkg_dir}/resources/model-pricing"

    echo "==> Building ${goos}/${goarch} binary..."
    (
      cd "${ROOT_DIR}/backend"
      CGO_ENABLED=0 GOOS="${goos}" GOARCH="${goarch}" go build \
        -tags embed \
        -trimpath \
        -ldflags="-s -w -X main.Version=${VERSION} -X main.Commit=${COMMIT} -X main.Date=${BUILD_DATE} -X main.BuildType=release -X main.UpdateRepo=${UPDATE_REPO}" \
        -o "${pkg_dir}/${bin_name}" \
        ./cmd/server
    )
    if [[ "${goos}" != "windows" ]]; then
      chmod 0755 "${pkg_dir}/${bin_name}"
    fi

    cp "${ROOT_DIR}/LICENSE" "${pkg_dir}/"
    cp "${ROOT_DIR}/deploy/config.example.yaml" "${ROOT_DIR}/deploy/sub2apipro.service" "${ROOT_DIR}/deploy/MANUAL_DEPLOY.md" "${pkg_dir}/deploy/"
    mkdir -p "${pkg_dir}/docs/screenshots"
    cp -R "${ROOT_DIR}/docs/screenshots/baota" "${pkg_dir}/docs/screenshots/"
    cp -R "${ROOT_DIR}/deploy/baota/." "${pkg_dir}/deploy/baota/"
    cp -R "${ROOT_DIR}/backend/resources/model-pricing/." "${pkg_dir}/resources/model-pricing/"

    archive_base="${PROJECT}_${VERSION}_${goos}_${goarch}"
    if [[ "${fmt}" == "zip" ]]; then
      (cd "${pkg_dir}" && zip -qr "${OUTPUT_DIR}/${archive_base}.zip" .)
    else
      COPYFILE_DISABLE=1 tar -czf "${OUTPUT_DIR}/${archive_base}.tar.gz" -C "${pkg_dir}" .
    fi
    echo "    -> ${archive_base}.${fmt}"
  done
fi

# -----------------------------------------------------------------------------
# 2. Package Docker & Baota Panel Deployment Bundle (.tar.gz & .zip)
# -----------------------------------------------------------------------------
echo "==> Packaging Docker & Baota deployment bundle..."
docker_stage="${STAGE_ROOT}/${PROJECT}_${VERSION}_docker_deploy"
mkdir -p "${docker_stage}/baota"

cp "${ROOT_DIR}/deploy/docker-compose.yml" \
   "${ROOT_DIR}/deploy/docker-compose.bt.yml" \
   "${ROOT_DIR}/deploy/docker-compose.local.yml" \
   "${ROOT_DIR}/deploy/docker-compose.standalone.yml" \
   "${ROOT_DIR}/deploy/Caddyfile" \
   "${ROOT_DIR}/deploy/Dockerfile" \
   "${ROOT_DIR}/deploy/docker-entrypoint.sh" \
   "${ROOT_DIR}/deploy/config.example.yaml" \
   "${ROOT_DIR}/deploy/DOCKER.md" \
   "${ROOT_DIR}/deploy/MANUAL_DEPLOY.md" \
   "${ROOT_DIR}/LICENSE" \
   "${docker_stage}/"
# Pin new standard Compose installs to the packaged version. Existing .env files stay untouched.
awk -v version="${VERSION}" '
  /^IMAGE_TAG=/ { $0 = "IMAGE_TAG=" version }
  /^APPLE_CONTAINER_SUB2API_IMAGE=ghcr.io\/vliso\/sub2apipro:/ { sub(/:[^:]*$/, ":" version) }
  { print }
' \
  "${ROOT_DIR}/deploy/.env.example" > "${docker_stage}/.env.example"
cp -R "${ROOT_DIR}/deploy/baota/." "${docker_stage}/baota/"
mkdir -p "${docker_stage}/docs/screenshots"
cp -R "${ROOT_DIR}/docs/screenshots/baota" "${docker_stage}/docs/screenshots/"
sed 's|[.][.]/docs/screenshots/|docs/screenshots/|g' "${ROOT_DIR}/deploy/MANUAL_DEPLOY.md" > "${docker_stage}/MANUAL_DEPLOY.md"
chmod +x "${docker_stage}/docker-entrypoint.sh"

COPYFILE_DISABLE=1 tar -czf "${OUTPUT_DIR}/${PROJECT}_${VERSION}_docker_deploy.tar.gz" -C "${STAGE_ROOT}" "${PROJECT}_${VERSION}_docker_deploy"
(cd "${STAGE_ROOT}" && zip -qr "${OUTPUT_DIR}/${PROJECT}_${VERSION}_docker_deploy.zip" "${PROJECT}_${VERSION}_docker_deploy")
echo "    -> ${PROJECT}_${VERSION}_docker_deploy.tar.gz / .zip"

# -----------------------------------------------------------------------------
# 3. Package Clean Source Code Archive (.tar.gz & .zip)
# -----------------------------------------------------------------------------
echo "==> Packaging clean source code archive..."
src_dir_name="${PROJECT}-${VERSION}-src"
src_stage="${STAGE_ROOT}/${src_dir_name}"
mkdir -p "${src_stage}"

rsync -a \
  --exclude='/.git' \
  --exclude='/output/' \
  --exclude='/plugins/' \
  --exclude='/issues/' \
  --exclude='/.codegraph/' \
  --exclude='/code-reviews/' \
  --exclude='/*.zip' \
  --exclude='/*.tgz' \
  --exclude='/*.tar.gz' \
  --exclude='__pycache__/' \
  --exclude='.DS_Store' \
  --exclude='node_modules/' \
  --exclude='frontend/node_modules/' \
  --exclude='frontend/dist/' \
  --exclude='frontend/coverage/' \
  --exclude='.vite/' \
  --exclude='.gocache/' \
  --exclude='backend/.gocache/' \
  --exclude='backend/bin/' \
  --exclude='backend/server' \
  --exclude='backend/sub2api' \
  --exclude='backend/sub2apipro' \
  --exclude='backend/data/' \
  --exclude='backend/config.yaml' \
  --exclude='backend/.installed' \
  --exclude='deploy/config.yaml' \
  --exclude='backend/internal/web/dist/' \
  --exclude='release/' \
  --exclude='dist/' \
  --exclude='release-input/' \
  --exclude='.release-context/' \
  --exclude='*.log' \
  --exclude='.env' \
  --exclude='.env.local' \
  --exclude='.env.*.local' \
  --exclude='deploy/.env' \
  "${ROOT_DIR}/" "${src_stage}/"

# Ensure backend/internal/web/dist/.keep exists so go:embed all:dist matches even before frontend build
mkdir -p "${src_stage}/backend/internal/web/dist"
touch "${src_stage}/backend/internal/web/dist/.keep"

COPYFILE_DISABLE=1 tar -czf "${OUTPUT_DIR}/${PROJECT}_${VERSION}_source.tar.gz" -C "${STAGE_ROOT}" "${src_dir_name}"
(cd "${STAGE_ROOT}" && zip -qr "${OUTPUT_DIR}/${PROJECT}_${VERSION}_source.zip" "${src_dir_name}")
echo "    -> ${PROJECT}_${VERSION}_source.tar.gz / .zip"

# -----------------------------------------------------------------------------
# 4. Generate SHA-256 checksums.txt (when running standalone full packaging)
# -----------------------------------------------------------------------------
if [[ "${ONLY_BUNDLES}" != true ]]; then
  echo "==> Generating checksums.txt..."
  (
    cd "${OUTPUT_DIR}"
    rm -f checksums.txt
    if command -v sha256sum >/dev/null 2>&1; then
      sha256sum ${PROJECT}_${VERSION}_*.tar.gz ${PROJECT}_${VERSION}_*.zip > checksums.txt
    else
      shasum -a 256 ${PROJECT}_${VERSION}_*.tar.gz ${PROJECT}_${VERSION}_*.zip > checksums.txt
    fi
  )
  echo "==> Done! Release artifacts in ${OUTPUT_DIR}:"
  ls -lh "${OUTPUT_DIR}"
fi
