# fast-blueprint — development tasks

# List available recipes
default:
    @just --list

# Build the binary
build:
    go build -ldflags "-X fast-blueprint/cmd.Version=$(git describe --tags --always --dirty 2>/dev/null || echo dev)" -o bin/fast-blueprint .

# Run all tests
test:
    go test ./... -count=1

# Vet + tests
check:
    go vet ./...
    go test ./... -count=1

# Run the CLI (pass args after --, e.g. `just run -- new demo -y`)
run *args: build
    ./bin/fast-blueprint {{args}}

# Render every matrix recipe into ./tmp-smoke and py-compile the output
smoke:
    go test ./internal/scaffold/ -run TestRenderMatrix -v -count=1
