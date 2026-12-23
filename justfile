# valjean-ext development tasks

# Never fetch newclarity modules through Go's public proxy.
export GOPRIVATE := "github.com/newclarity/*"

# Show available commands
help:
    @just --list

# Vet and run all tests
test:
    go vet ./...
    go test ./...

# Check the stability contracts with go-stability's gostab, built from the
# commit named here because it has no released version yet
lint:
    #!/usr/bin/env bash
    set -euo pipefail
    commit=ebafae94c7f44035bb06885472438bdf48939c13
    gostab="$(pwd)/.work/gostab-${commit:0:12}"
    if [ ! -x "${gostab}" ]; then
        src="$(mktemp -d)"
        trap 'rm -rf "${src}"' EXIT
        git clone -q https://github.com/mikeschinkel/go-stability "${src}"
        git -C "${src}" checkout -q "${commit}"
        mkdir -p .work
        go -C "${src}/cmd/gostab" build -o "${gostab}" .
    fi
    GOPROXY=off "${gostab}" lint

# Rewrite schemas/ after a change to a message, and add missing contracts
contracts:
    go test . -run TestContracts -update
