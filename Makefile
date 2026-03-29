.PHONY: run build tidy docker-up docker-down swagger test coverage lint

run: swagger
	env -u GOROOT go run ./cmd/api

build: swagger
	env -u GOROOT go build -o bin/api ./cmd/api

tidy:
	env -u GOROOT go mod tidy

test:
	env -u GOROOT go test ./...

coverage:
	@env -u GOROOT go test ./internal/... -coverprofile=coverage.out 2>/dev/null; true
	@env -u GOROOT go tool cover -func=coverage.out | tail -1
	@env -u GOROOT go tool cover -html=coverage.out -o coverage.html
	@echo "HTML report: coverage.html"

lint:
	@which golangci-lint > /dev/null 2>&1 || (echo "Installing golangci-lint..." && \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | \
		sh -s -- -b $$(go env GOPATH)/bin v1.64.8)
	env -u GOROOT golangci-lint run ./...

swagger:
	@which swag > /dev/null 2>&1 || (echo "Downloading swag..." && curl -sL https://github.com/swaggo/swag/releases/download/v1.16.4/swag_1.16.4_Linux_x86_64.tar.gz | tar -xz -C /tmp/ swag)
	@SWAG=$$(which swag 2>/dev/null || echo "/tmp/swag"); $$SWAG init -g cmd/api/main.go -o docs/swagger
	@echo "Swagger docs generated at docs/swagger/"

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f api
