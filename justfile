default:
    @just --list

run *args="":
    go run ./cmd/waypoint {{args}}

build:
    mkdir -p build
    go build -o build/waypoint ./cmd/waypoint

test-unit *args="":
    go test {{args}} ./...

test *args="":
    go test -count=1 -parallel=4 -timeout=10m {{args}} --tags integration ./...

fmt:
    golangci-lint fmt ./...

vet:
    go vet ./...

lint:
    golangci-lint run

check: fmt vet test

clean:
    rm -rf build/
    go clean

generate-api:
    go generate ./internal/api

check-api: generate-api
    git diff --exit-code -- internal/api
    test -z "$(git ls-files --others --exclude-standard internal/api)"
