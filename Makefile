.PHONY: build run test vet tidy phase6 phase6-sandbox sandbox-up sandbox-down sandbox-restart sandbox-logs sandbox-status sandbox-health sandbox-migrate sandbox-reconcile sandbox-dlq-replay sandbox-bootstrap-admin help

COMPOSE=docker compose -f docker-compose.phase6.yml

help:
	@printf '%s\n' \
		'build                 - build all Go commands' \
		'run                   - start the full application sandbox' \
		'test                  - run the architecture race tests' \
		'vet                   - run go vet' \
		'tidy                  - tidy Go modules' \
		'phase6                - run the Phase 6 quality gate' \
		'sandbox-up           - start the application sandbox in the background' \
		'sandbox-down         - stop and remove the application sandbox' \
		'sandbox-restart      - restart the application sandbox' \
		'sandbox-logs         - follow application sandbox logs' \
		'sandbox-status       - show application sandbox status' \
		'sandbox-health       - check API health, readiness, and metrics' \
		'sandbox-migrate      - apply migrations in the sandbox' \
		'sandbox-reconcile       - replay reconciliation-required events' \
		'sandbox-dlq-replay      - replay DLQ events' \
		'sandbox-bootstrap-admin - seed roles and assign System Administrator in sandbox'

build:
	go build ./cmd/...

run: sandbox-up

test:
	go test -race ./tests/architecture/...

vet:
	go vet ./...

tidy:
	go mod tidy

phase6:
	go vet ./...
	go test -race ./...
	go test ./tests/architecture/...

phase6-sandbox:
	docker compose -f docker-compose.phase6.yml up --build --abort-on-container-exit

sandbox-up:
	$(COMPOSE) up --build -d

sandbox-down:
	$(COMPOSE) down

sandbox-restart:
	$(COMPOSE) restart

sandbox-logs:
	$(COMPOSE) logs -f

sandbox-status:
	$(COMPOSE) ps

sandbox-health:
	@printf 'health: '
	@curl --fail --silent --show-error http://localhost:8080/healthz
	@printf '\nreadiness: '
	@curl --fail --silent --show-error http://localhost:8080/readyz
	@printf '\nmetrics: '
	@curl --fail --silent --show-error http://localhost:8080/metrics >/dev/null && echo 'available'

sandbox-migrate:
	$(COMPOSE) run --rm migrate

sandbox-reconcile:
	$(COMPOSE) run --rm -e DATABASE_URL=postgres://postgres:postgres@postgres:5432/sales_backend_test?sslmode=disable migrate ./admin reconcile

sandbox-dlq-replay:
	$(COMPOSE) run --rm -e DATABASE_URL=postgres://postgres:postgres@postgres:5432/sales_backend_test?sslmode=disable migrate ./admin dlq-replay

sandbox-bootstrap-admin:
	$(COMPOSE) run --rm -e DATABASE_URL=postgres://postgres:postgres@postgres:5432/sales_backend_test?sslmode=disable migrate ./admin bootstrap-admin --tenant $${TENANT_ID:-11111111-1111-1111-1111-111111111111} --company $${COMPANY_ID:-22222222-2222-2222-2222-222222222222} --user $${USER_ID:-33333333-3333-3333-3333-333333333333} --username $${ADMIN_USERNAME:-admin} --password $${ADMIN_PASSWORD:-admin123}
