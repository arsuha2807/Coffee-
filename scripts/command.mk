.PHONY: up down logs test cov mock generate-api vet
up:
	docker compose up --build -d
down:
	docker compose down
logs:
	docker compose logs -f menu orders
generate-api:
	sh ./scripts/generate.sh
mock:
	cd menu && mockery --config .mockery.yaml
	cd orders && mockery --config .mockery.yaml
test:
	cd menu && go test ./...
	cd orders && go test ./...
cov:
	cd menu && go test -coverprofile=coverage.out ./internal/services/menuService
	cd menu && go tool cover -func=coverage.out
	cd orders && go test -coverprofile=coverage.out ./internal/services/ordersService
	cd orders && go tool cover -func=coverage.out
vet:
	cd menu && go vet ./...
	cd orders && go vet ./...
