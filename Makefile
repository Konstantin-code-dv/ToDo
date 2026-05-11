include .env
export

export PROJECT_ROOT := $(CURDIR)

env-up:
	docker compose up -d todoapp-postgres

env-down:
	docker compose down todoapp-postgres

env-cleanup:
	@cleanup.bat


migrate-create:
	@if "$(seq)"=="" ( \
		echo Отсутствует необходимый параметр seq. Пример: seq=init && \
		exit 1 \
	)
	docker compose run --rm todo-postgres-migrate create -ext sql -dir /migrations -seq "$(seq)"

migrate-up:
	make migrate-action action=up

migrate-down:
	make migrate-action action=down

migrate-action:
	@if "$(action)"=="" ( \
		echo Отсутствует необходимый параметр action. Пример: action=up && \
		exit /b 1 \
	)
	docker compose run --rm todo-postgres-migrate -path /migrations -database "postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@todoapp-postgres:5432/$(POSTGRES_DB)?sslmode=disable" $(action)