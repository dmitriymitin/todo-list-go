.PHONY: server-go-run
server-go-run:
	cd server && go mod tidy && go run ./cmd/todoapp/main.go

.PHONY: server-migrate-create
server-migrate-create:
	@if [ -z "$(seq)" ]; then \
		echo "Отсутствует необходимый параметр seq. Пример: make ... seq=init"; \
		exit 1; \
	fi; \
	migrate create -ext sql \
	               -dir "$(MIGRATIONS_HOST_DIR)" \
	               -seq "$(seq)"

.PHONY: server-migrate-action
server-migrate-action:
	@if [ -z "$(action)" ]; then \
		echo 'Отсутствует необходимый параметр action. Пример: make migrate-action action="down 1"'; \
		exit 1; \
	fi
	$(COMPOSE_DEV) run --rm --no-deps todoapp-postgres-migrate $(action)

.PHONY: server-migrate-up
server-migrate-up:
	$(MAKE) server-migrate-action action=up

.PHONY: server-migrate-down
server-migrate-down:
	$(MAKE) server-migrate-action action="down 1"

.PHONY: server-sql-lint
server-sql-lint:
	sqlfluff lint "$(MIGRATIONS_HOST_DIR)"

.PHONY: server-sql-lint-fix
server-sql-lint-fix:
	sqlfluff fix "$(MIGRATIONS_HOST_DIR)"