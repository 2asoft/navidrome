#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'EOF'
Usage: scripts/local-dev.sh <command>

Commands:
  dirs          Create local data, media, and log directories
  deps          Install missing local build dependencies
  build         Build frontend and local binary with filtered console output
  run           Run local binary with filtered console output
  docker-image  Build local Docker image with filtered console output
  docker-run    Run local Docker image with filtered console output
  docker-check  Start local Docker image briefly, verify HTTP responds, then stop it

Environment:
  LOCAL_DATA_DIR      Data directory. Default: data
  LOCAL_MUSIC_DIR     Media directory. Default: music
  LOCAL_LOG_DIR       Full log directory. Default: tmp/local/logs
  LOCAL_DOCKER_TAG    Docker image tag. Default: navidrome:local
  LOCAL_PORT          Host port. Default: 4533
  GO_BUILD_TAGS       Go build tags. Default: netgo,sqlite_fts5
  LOG_FILTER          Extended regex printed to console. Full logs are always saved.
EOF
}

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

LOCAL_DATA_DIR="${LOCAL_DATA_DIR:-data}"
LOCAL_MUSIC_DIR="${LOCAL_MUSIC_DIR:-music}"
LOCAL_LOG_DIR="${LOCAL_LOG_DIR:-tmp/local/logs}"
LOCAL_DOCKER_TAG="${LOCAL_DOCKER_TAG:-navidrome:local}"
LOCAL_PORT="${LOCAL_PORT:-4533}"
GO_BUILD_TAGS="${GO_BUILD_TAGS:-netgo,sqlite_fts5}"
LOG_FILTER="${LOG_FILTER:-error|warn|panic|fatal|failed|listening|server|scan|import|complete|http:|http server|ready|built|exporting|naming|writing image}"

mkdirs() {
  mkdir -p "$LOCAL_DATA_DIR" "$LOCAL_MUSIC_DIR" "$LOCAL_LOG_DIR"
  printf 'local data:  %s\n' "$ROOT_DIR/$LOCAL_DATA_DIR"
  printf 'local media: %s\n' "$ROOT_DIR/$LOCAL_MUSIC_DIR"
  printf 'local logs:  %s\n' "$ROOT_DIR/$LOCAL_LOG_DIR"
}

log_path() {
  local name="$1"
  printf '%s/%s-%s.log' "$LOCAL_LOG_DIR" "$name" "$(date +%Y%m%d-%H%M%S)"
}

run_filtered() {
  local name="$1"
  shift
  mkdirs >/dev/null
  local logfile
  logfile="$(log_path "$name")"
  printf 'full log: %s\n' "$ROOT_DIR/$logfile"
  printf 'console filter: %s\n' "$LOG_FILTER"
  set +e
  "$@" 2>&1 | tee "$logfile" | awk -v pattern="$LOG_FILTER" 'BEGIN { IGNORECASE=1 } $0 ~ pattern { print; fflush() }'
  local status=${PIPESTATUS[0]}
  set -e
  if [ "$status" -ne 0 ]; then
    printf 'command failed: exit %s; last 80 log lines:\n' "$status" >&2
    tail -n 80 "$logfile" >&2
  fi
  return "$status"
}

deps() {
  run_filtered local-deps bash -c '
    set -euo pipefail
    if [ ! -x ui/node_modules/.bin/vite ]; then
      cd ui
      npm ci
    else
      printf "ui node dependencies already installed\n"
    fi
  ' bash
}

build() {
  local git_sha git_tag
  git_sha="$(git rev-parse --short HEAD 2>/dev/null || printf source_archive)"
  git_tag="$(git describe --tags "$(git rev-list --tags --max-count=1 2>/dev/null)" 2>/dev/null || printf local)-SNAPSHOT"
  run_filtered local-build env GIT_SHA="$git_sha" GIT_TAG="$git_tag" GO_BUILD_TAGS="$GO_BUILD_TAGS" bash -c '
    set -euo pipefail
    if [ ! -x ui/node_modules/.bin/vite ]; then
      cd ui
      npm ci
      cd ..
    fi
    cd ui
    npm run build
    cd ..
    go build \
      -ldflags="-X github.com/navidrome/navidrome/consts.gitSha=$GIT_SHA -X github.com/navidrome/navidrome/consts.gitTag=$GIT_TAG" \
      -tags="$GO_BUILD_TAGS"
  ' bash
}

run_binary() {
  if [ ! -x ./navidrome ]; then
    printf './navidrome not found; run `just build` first\n' >&2
    exit 1
  fi
  run_filtered local-run env \
    ND_DATAFOLDER="$ROOT_DIR/$LOCAL_DATA_DIR" \
    ND_MUSICFOLDER="$ROOT_DIR/$LOCAL_MUSIC_DIR" \
    ND_PORT="$LOCAL_PORT" \
    ./navidrome
}

docker_image() {
  local git_sha git_tag
  git_sha="$(git rev-parse --short HEAD 2>/dev/null || printf source_archive)"
  git_tag="$(git describe --tags "$(git rev-list --tags --max-count=1 2>/dev/null)" 2>/dev/null || printf local)-SNAPSHOT"
  run_filtered docker-build env DOCKER_BUILDKIT=1 docker build \
    --progress=plain \
    --build-arg "GIT_SHA=$git_sha" \
    --build-arg "GIT_TAG=$git_tag" \
    --tag "$LOCAL_DOCKER_TAG" \
    .
}

docker_run() {
  run_filtered docker-run docker run --rm \
    --name navidrome-local \
    -p "$LOCAL_PORT:4533" \
    -v "$ROOT_DIR/$LOCAL_DATA_DIR:/data" \
    -v "$ROOT_DIR/$LOCAL_MUSIC_DIR:/music:ro" \
    "$LOCAL_DOCKER_TAG"
}

docker_check() {
  mkdirs >/dev/null
  local logfile container host_port ok
  logfile="$(log_path docker-check)"
  container="navidrome-local-check"
  docker rm -f "$container" >/dev/null 2>&1 || true
  printf 'full log: %s\n' "$ROOT_DIR/$logfile"
  docker run -d \
    --name "$container" \
    -p "127.0.0.1::4533" \
    -v "$ROOT_DIR/$LOCAL_DATA_DIR:/data" \
    -v "$ROOT_DIR/$LOCAL_MUSIC_DIR:/music:ro" \
    "$LOCAL_DOCKER_TAG" >/dev/null
  trap 'docker rm -f navidrome-local-check >/dev/null 2>&1 || true' EXIT
  host_port="$(docker port "$container" 4533/tcp | sed 's/.*://')"
  ok=false
  for _ in $(seq 1 30); do
    docker logs "$container" >"$logfile" 2>&1 || true
    if [ "$(docker inspect -f '{{.State.Running}}' "$container" 2>/dev/null || true)" != "true" ]; then
      break
    fi
    if curl -fsS "http://127.0.0.1:$host_port/" >/dev/null 2>&1; then
      ok=true
      break
    fi
    sleep 1
  done
  docker logs "$container" >"$logfile" 2>&1 || true
  awk -v pattern="$LOG_FILTER" 'BEGIN { IGNORECASE=1 } $0 ~ pattern { print }' "$logfile" || true
  if [ "$ok" != true ]; then
    printf 'container smoke check failed; last 80 log lines:\n' >&2
    tail -n 80 "$logfile" >&2
    exit 1
  fi
  printf 'container smoke check passed: http://127.0.0.1:%s/\n' "$host_port"
}

case "${1:-}" in
  dirs) mkdirs ;;
  deps) deps ;;
  build) build ;;
  run) run_binary ;;
  docker-image) docker_image ;;
  docker-run) docker_run ;;
  docker-check) docker_check ;;
  -h|--help|help) usage ;;
  *) usage >&2; exit 2 ;;
esac
