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
	go test ./...

.PHONY: cov
cov:
	@sh ./scripts/coverage.sh
