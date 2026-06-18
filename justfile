set dotenv-load := true

export LOCAL_DATA_DIR := env_var_or_default("LOCAL_DATA_DIR", "data")
export LOCAL_MUSIC_DIR := env_var_or_default("LOCAL_MUSIC_DIR", "music")
export LOCAL_LOG_DIR := env_var_or_default("LOCAL_LOG_DIR", "tmp/local/logs")
export LOCAL_DOCKER_TAG := env_var_or_default("LOCAL_DOCKER_TAG", "navidrome:local")
export LOCAL_PORT := env_var_or_default("LOCAL_PORT", "4533")
export GO_BUILD_TAGS := env_var_or_default("GO_BUILD_TAGS", "netgo,sqlite_fts5")
export LOG_FILTER := env_var_or_default("LOG_FILTER", "error|warn|panic|fatal|failed|listening|server|scan|import|complete|http:|http server|ready|built|exporting|naming|writing image")

# List available recipes
default:
    @just --list

# Create local data, media, and filtered-log directories
dirs:
    ./scripts/local-dev.sh dirs

# Install missing local build dependencies
deps: dirs
    ./scripts/local-dev.sh deps

# Build frontend and local binary; full log saved under LOCAL_LOG_DIR, filtered output printed
build: dirs
    ./scripts/local-dev.sh build

# Run local binary against LOCAL_DATA_DIR and LOCAL_MUSIC_DIR
run: dirs
    ./scripts/local-dev.sh run

# Build local Docker image tagged LOCAL_DOCKER_TAG
image: dirs
    ./scripts/local-dev.sh docker-image

# Run local Docker image tagged LOCAL_DOCKER_TAG
container: dirs
    ./scripts/local-dev.sh docker-run

# Smoke-check local Docker image starts and serves HTTP, then stop it
check-container: dirs
    ./scripts/local-dev.sh docker-check

# Build image, then run it
up: image
    ./scripts/local-dev.sh docker-run
