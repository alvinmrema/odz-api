include .env

GOOSE ?= goose
DB_URL ?= $(DATABASE_URL)
MIGRATIONS_PATH ?= ./migrations
MIGRATION_ARG := $(word 2,$(MAKECMDGOALS))

define require_migration_arg
	@test -n "$(MIGRATION_ARG)" || (echo "Usage: make $(1) <version-or-name>"; exit 1)
endef

# Generating Swagger Docs
.PHONY: gen-docs
gen-docs:
	@swag init -g main.go -d ./cmd/api,./internal --exclude ./internal/features/admin --parseDependency --parseInternal -o ./docs --packageName docs && swag fmt -d ./docs
	@swag init -g admin_docs.go -d ./cmd/api,./internal/features/admin,./internal/httpbase --parseDependency --parseInternal -o ./docs/admin --packageName admindocs --instanceName admin && swag fmt -d ./docs/admin

# GOOSE Migration
.PHONY: migration-up
migration-up:
	@$(GOOSE) -dir $(MIGRATIONS_PATH) postgres $(DB_URL) up

.PHONY: migration-status
migration-status:
	@$(GOOSE) -dir $(MIGRATIONS_PATH) postgres $(DB_URL) status

.PHONY: migration-down
migration-down:
	@$(GOOSE) -dir $(MIGRATIONS_PATH) postgres $(DB_URL) down

.PHONY: migration-version
migration-version:
	@$(GOOSE) -dir $(MIGRATIONS_PATH) postgres $(DB_URL) version

.PHONY: migration-up-to
migration-up-to:
	$(call require_migration_arg,migration-up-to)
	@$(GOOSE) -dir $(MIGRATIONS_PATH) postgres $(DB_URL) up-to $(MIGRATION_ARG)

.PHONY: migration-create
migration-create:
	$(call require_migration_arg,migration-create)
	@$(GOOSE) -s create -dir $(MIGRATIONS_PATH) create_$(MIGRATION_ARG) sql

.PHONY: migration-down-to
migration-down-to:
	$(call require_migration_arg,migration-down-to)
	@$(GOOSE) -dir $(MIGRATIONS_PATH) postgres $(DB_URL) down-to $(MIGRATION_ARG)

.PHONY: migration-reset
migration-reset:
	@$(GOOSE) -dir $(MIGRATIONS_PATH) postgres $(DB_URL) reset

%:
	@:
