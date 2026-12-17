.PHONY: generate-api
generate-api:
	@sh ./scripts/generate.sh

.PHONY: up
up:
	docker compose up -d --build

.PHONY: down
down:
	docker compose down

.PHONY: test
test:
	GOWORK=off go -C ticket test ./...
	GOWORK=off go -C history test ./...
	GOWORK=off go -C notification test ./...

.PHONY: cov
cov:
	@sh ./scripts/coverage.sh

.PHONY: mock
mock:
	go run github.com/vektra/mockery/v3@v3.5.5
