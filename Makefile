ifneq ("$(wildcard .env)","")
	include .env
	export
endif

PACKAGES ?= ./...
MIGRATE_VERSION ?= v4.20.1
SQLC_VERSION ?= v1.31.1
COMPOSE = docker compose -f docker-compose-dev.yml

## help: Display list of commands
.PHONY: help
help: Makefile
	@sed -n 's|^##||p' $< | column -t -s ':' | sort

## init: add tools
.PHONY: init
init:
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@$(MIGRATE_VERSION)
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)

## build: build all components for prod
.PHONY: build
build: go-build

## lint: golang
.PHONY: lint
lint: go-lint

## go-dev: build app golang
.PHONY: go-dev
go-dev:
	go run ./cmd/webapp

## go-lint: lint golang
.PHONY: go-lint
go-lint:
	golangci-lint run $(PACKAGES)

## go-build: build app golang
.PHONY: go-build
go-build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/memoriesbox ./cmd/webapp

## go-mocks: generate mocks
.PHONY: go-mocks
go-mocks:
	go generate $(PACKAGES)

## go-tests: run test on golang
.PHONY: go-tests
go-tests:
	go test -race -cover $(PACKAGES)

## go-tests-coverage: run test on golang with cover output
.PHONY: go-tests-coverage
go-tests-coverage:
	go test -race -coverprofile=cover.out $(PACKAGES) && go tool cover -html=cover.out

## go-tests-dbless: run test without DB
.PHONY: go-tests-dbless
go-tests-dbless:
	go test -race -short $(PACKAGES)

## deps-run: start sidecars
.PHONY: deps-run
deps-run:
	$(COMPOSE) up -d

## deps-logs: get logs sidecars
.PHONY: deps-logs
deps-logs:
	$(COMPOSE) logs -f

## db-migrate-up: launch migrate up
.PHONY: db-migrate-up
db-migrate-up:
	migrate -database "$${POSTGRESQL_URL}" -path ./db/migrations up

## db-migrate-down: revert last migrate
.PHONY: db-migrate-down
db-migrate-down:
	migrate -database "$${POSTGRESQL_URL}" -path ./db/migrations down 1

## db-sqlc: generate Go code from db/queries and db/migrations
.PHONY: db-sqlc
db-sqlc:
	sqlc generate

## db-migrate-create: add a new migration files (make db-migrate-create name=foo)
.PHONY: db-migrate-create
db-migrate-create:
	migrate create -ext sql -dir db/migrations -format unix $(name)

## docker-build: build container
.PHONY: docker-build
docker-build:
	docker buildx build --platform linux/amd64,linux/arm64 .
