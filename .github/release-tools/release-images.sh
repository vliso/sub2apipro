#!/usr/bin/env bash
set -euo pipefail
: "${RELEASE_VERSION:?}" "${RELEASE_SHA:?}" "${GITHUB_REPOSITORY:?}" "${RUNNER_TEMP:?}"
owner=${GITHUB_REPOSITORY%%/*}
repo_name=${GITHUB_REPOSITORY##*/}
owner=$(printf '%s' "$owner" | tr '[:upper:]' '[:lower:]')
image_name=${IMAGE_NAME:-$(printf '%s' "$repo_name" | tr '[:upper:]' '[:lower:]')}
registries=("ghcr.io/${owner}/${image_name}")
if [[ ${SIMPLE_RELEASE:-false} != true && ${DOCKERHUB_USERNAME:-skip} != skip ]]; then
  registries+=("${DOCKERHUB_USERNAME}/${image_name}")
fi
# Publish mutable aliases only once the release and its assets have succeeded.
if [[ ${1:-build} == promote ]]; then
  if [[ ${DRY_RUN:-false} == true || $RELEASE_VERSION == *-* ]]; then exit 0; fi
  major=${RELEASE_VERSION%%.*}
  minor=${RELEASE_VERSION#*.}; minor=${minor%%.*}
  for registry in "${registries[@]}"; do
    tags=(--tag "$registry:latest")
    if [[ ${SIMPLE_RELEASE:-false} != true ]]; then
      tags+=(--tag "$registry:$major.$minor" --tag "$registry:$major")
    fi
    docker buildx imagetools create --prefer-index=false "${tags[@]}" "$registry:$RELEASE_VERSION"
  done
  exit 0
fi
arches=(amd64 arm64)
if [[ ${SIMPLE_RELEASE:-false} == true ]]; then arches=(amd64); fi
for arch in "${arches[@]}"; do
  args=(--platform "linux/$arch" --file ".release-context/$arch/Dockerfile"
    --label "org.opencontainers.image.title=${image_name}"
    --label "org.opencontainers.image.version=$RELEASE_VERSION"
    --label "org.opencontainers.image.revision=$RELEASE_SHA"
    --label "org.opencontainers.image.source=https://github.com/$GITHUB_REPOSITORY")
  for registry in "${registries[@]}"; do
    args+=(--tag "$registry:$RELEASE_VERSION-$arch")
    if [[ ${SIMPLE_RELEASE:-false} == true ]]; then
      args+=(--tag "$registry:$RELEASE_VERSION")
    fi
  done
  if [[ ${DRY_RUN:-false} == true ]]; then
    args+=(--output "type=oci,dest=$RUNNER_TEMP/${image_name}-$arch.oci.tar")
  else
    args+=(--push)
  fi
  docker buildx build "${args[@]}" ".release-context/$arch"
done
if [[ ${DRY_RUN:-false} != true && ${SIMPLE_RELEASE:-false} != true ]]; then
  for registry in "${registries[@]}"; do
    docker buildx imagetools create \
      --tag "$registry:$RELEASE_VERSION" \
      "$registry:$RELEASE_VERSION-amd64" "$registry:$RELEASE_VERSION-arm64"
  done
fi
