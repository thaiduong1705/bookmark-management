run:
	go run cmd/api/main.go

build:
	go build -o /dev/null cmd/api/main.go

migrate:
	go run ./cmd/migrations/main.go

swagger:
	swag init -g cmd/api/main.go

# Mocks use mockery v3: go install github.com/vektra/mockery/v3@latest
mocks:
	mockery --config .mockery.yml

mocks-pkg:
	mockery --config pkg/.mockery.yml

COVERAGE_EXCLUDE=mocks|main.go|test|docs|config.go|client.go
COVERAGE_THRESHOLD=80

test:
	go test ./... -coverprofile=coverage.tmp -covermode=atomic -coverpkg=./... -p 1
	grep -vE "$(COVERAGE_EXCLUDE)" coverage.tmp > coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@total=$$(go tool cover -func=coverage.out | grep total: | awk '{print $$3}' | sed 's/%//'); \
	if [ $$(echo "$$total < $(COVERAGE_THRESHOLD)" | bc -l) -eq 1 ]; then \
		echo "Coverage ($$total%) is below threshold ($(COVERAGE_THRESHOLD)%)"; \
		exit 1; \
	else \
		echo "Coverage ($$total%) meets threshold ($(COVERAGE_THRESHOLD)%)"; \
	fi

IMAGE = "$$DOCKER_USERNAME"
VERSION ?= latest

docker-test:
	docker build --target test --no-cache --progress=plain .

docker-build:
	docker build --target runner -t $(IMAGE)/bookmark_service:$(VERSION) .
	docker build -f Dockerfile.migrate -t $(IMAGE)/bookmark_migrate:$(VERSION) .


docker-login:
	echo "$$DOCKER_PASSWORD" | docker login -u "$$DOCKER_USERNAME" --password-stdin

docker-push:
	docker push $(IMAGE)/bookmark_service:$(VERSION)
	docker push $(IMAGE)/bookmark_migrate:$(VERSION)

