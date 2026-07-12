# Kubudget: Development scripts

INSTALL_PATH := "$HOME/.local"

# Default command
_default:
    @just --list --unsorted

# Sync Go modules
tidy:
    go mod tidy
    @echo "All modules synced, Go workspace ready!"

# CLI local run wrapper
kubudget *args:
    @go run . {{ args }}

# Run all BDD tests
test:
    @echo "Running unit tests!"
    @go clean -testcache
    go test -cover ./...

# Build the binary
build:
    #!/usr/bin/env bash
    # Detect OS and architecture
    case "$(uname -s)" in
        Linux*) OS="linux" ;;
        Darwin*) OS="darwin" ;;
        *) echo "Error: Unsupported OS (${OS})"; exit 1 ;;
    esac
    case "$(uname -m)" in
        x86_64) ARCH="amd64" ;;
        aarch64) ARCH="arm64" ;;
        arm64) ARCH="arm64" ;;
        *) echo "Error: Unsupported architecture (${ENV_ARCH})"; exit 1 ;;
    esac

    echo "Building kubudget for ${OS}/${ARCH}..."
    go mod download all
    CGO_ENABLED=0 GOOS="${OS}" GOARCH="${ARCH}" go build -o ./kubudget .
    echo "Built binary for kubudget successfully!"

# Install the binary locally
install-local: build
    #!/usr/bin/env bash
    set -eux
    echo "Installing kubudget locally..."
    BIN_PATH="{{ INSTALL_PATH }}/bin/kubudget"
    cp ./kubudget "${BIN_PATH}"
    chmod +x "${BIN_PATH}"
    echo "Installed kubudget locally!"

# Remove the local binary
uninstall-local:
    #!/usr/bin/env bash
    set -eux
    echo "Uninstalling kubudget..."
    BIN_PATH="{{ INSTALL_PATH }}/bin/kubudget"
    rm "${BIN_PATH}"
    echo "Uninstalled kubudget!"

# Update the project dependencies
update-deps:
    @echo "Updating project dependencies..."
    go get -u ./...
    go mod tidy

# Run the docs server locally
docs:
    mkdocs build --strict --clean
    mkdocs serve --open
