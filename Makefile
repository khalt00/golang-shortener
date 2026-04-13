APP_NAME   := golang-shortener
BUILD_DIR  := bin
BINARY     := $(BUILD_DIR)/$(APP_NAME)
MIGRATIONS := migrations
DB_PATH    := ./db/shortener.db

GO         := go
GOFLAGS    := CGO_ENABLED=1

.PHONY: all build run migrate migrate-down migrate-drop migrate-new

all: build

build:
	@mkdir -p $(BUILD_DIR)
	$(GOFLAGS) $(GO) build -o $(BINARY) ./...
	@echo "Built $(BINARY)"

run:
	$(GOFLAGS) $(GO) run ./main.go

migrate:
	@mkdir -p db
	$(GOFLAGS) $(GO) run -tags migrate ./scripts/migrate/main.go up $(DB_PATH) $(MIGRATIONS)

migrate-down:
	$(GOFLAGS) $(GO) run -tags migrate ./scripts/migrate/main.go down $(DB_PATH) $(MIGRATIONS)

migrate-drop:
	$(GOFLAGS) $(GO) run -tags migrate ./scripts/migrate/main.go drop $(DB_PATH) $(MIGRATIONS)

migrate-new:
	@test -n "$(name)" || (echo "usage: make migrate-new name=<migration_name>"; exit 1)
	$(GOFLAGS) $(GO) run -tags migrate ./scripts/migrate/main.go new $(MIGRATIONS) $(name)

