MIGRATIONS_HOST_DIR := ./migrations
COMPOSE_DEV := docker compose --env-file .env -f compose.yaml -f compose.dev.yaml

.DEFAULT_GOAL := server-go-run

.PHONY: server-go-run
server-go-run:
	export POSTGRES_HOST=localhost && \
	go mod tidy && go tool godotenv -f .env go run ./cmd/todoapp

.PHONY: migrate-create
migrate-create:
	@if [ -z "$(seq)" ]; then \
		echo "Отсутствует необходимый параметр seq. Пример: make migrate-create seq=init"; \
		exit 1; \
	fi; \
	migrate create -ext sql \
	               -dir "$(MIGRATIONS_HOST_DIR)" \
	               -seq "$(seq)"

.PHONY: migrate-action
migrate-action:
	@if [ -z "$(action)" ]; then \
		echo 'Отсутствует необходимый параметр action. Пример: make migrate-action action="down 1"'; \
		exit 1; \
	fi
	$(COMPOSE_DEV) run --rm --no-deps todoapp-postgres-migrate $(action)

.PHONY: migrate-up
migrate-up:
	$(MAKE) migrate-action action=up

.PHONY: migrate-down
migrate-down:
	$(MAKE) migrate-action action="down 1"

.PHONY: sql-lint
sql-lint:
	sqlfluff lint "$(MIGRATIONS_HOST_DIR)"

.PHONY: sql-lint-fix
sql-lint-fix:
	sqlfluff fix "$(MIGRATIONS_HOST_DIR)"

.PHONY: env-up
env-up:
	$(COMPOSE_DEV) up --wait

.PHONY: env-stop
env-stop:
	$(COMPOSE_DEV) --profile debug stop

.PHONY: env-down
env-down:
	$(COMPOSE_DEV) --profile debug down

.PHONY: env-cleanup
env-cleanup:
	@read -p "Очистить все volume файлы окружения? Опасность утери данных. [y/n]: " ans; \
	if [ "$$ans" = "y" ]; then \
		$(COMPOSE_DEV) down -v todoapp-postgres && \
		$(MAKE) env-up && \
		echo "Файлы окружения очищены"; \
	else \
		echo "Очистка окружения отменена"; \
	fi

.PHONY: env-port-forwarder-up
env-port-forwarder-up:
	$(COMPOSE_DEV) up -d todoapp-postgres-port-forwarder

.PHONY: env-port-forwarder-down
env-port-forwarder-down:
	$(COMPOSE_DEV) down todoapp-postgres-port-forwarder
