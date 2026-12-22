.PHONY: dev dev-down dev-reset seed mock test

dev:
	./scripts/dev-up.sh

dev-down:
	./scripts/dev-down.sh

dev-reset:
	./scripts/dev-down.sh --wipe
	./scripts/dev-up.sh

seed:
	docker compose run --rm seed

mock:
	docker compose exec -T postgres psql -U school -d school -q -o /dev/null < cmd/seed/mock.sql

test:
	go test ./...
	cd apps/mobile && flutter test
	cd apps/web && npm test --if-present && npx playwright test
