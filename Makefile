MIGRATE_CMD := go run ./cmd/migrate

.PHONY: migrate-version-local migrate-up-local migrate-reset-local

migrate-version-local:
	$(MIGRATE_CMD) version

migrate-up-local:
	$(MIGRATE_CMD) up

migrate-reset-local:
	$(MIGRATE_CMD) reset
