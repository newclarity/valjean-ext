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

# Rewrite schemas/ after a change to a message, and add missing contracts
contracts:
    go test . -run TestContracts -update
