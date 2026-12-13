export PROJECT_ROOT := $(CURDIR)

MIGRATIONS_HOST_DIR := ./server/migrations
COMPOSE_DEV := docker compose -f compose.yaml -f compose.dev.yaml

include $(wildcard __make__/*.mk)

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