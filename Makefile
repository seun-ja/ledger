        .PHONY: build test compose-up compose-down migrate serve worker lint
        GO ?= go

        build:
        $(GO) build ./...

        test:
        $(GO) test ./... -v

        serve:
        $(GO) run ./cmd/api

        worker:
        $(GO) run ./cmd/worker

        compose-up:
        docker compose up -d --build

        compose-down:
        docker compose down -v
