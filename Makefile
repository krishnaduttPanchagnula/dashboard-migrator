BINARY := dm
BIN_DIR := bin
GOFILES := $(shell find . -name '*.go' -not -path './bin/*')

.PHONY: all build test vet fmt fmt-check check migrate clean

all: check build

## build: compile the CLI into ./bin/dm
build:
	go build -o $(BIN_DIR)/$(BINARY) .

## test: run the test suite
test:
	go test ./...

## vet: run the go vet checks
vet:
	go vet ./...

## fmt: format the sources
fmt:
	gofmt -w $(GOFILES)

## fmt-check: fail when a source file is not formatted
fmt-check:
	@unformatted=$$(gofmt -l $(GOFILES)); \
	if [ -n "$$unformatted" ]; then \
		echo "not gofmt'ed:"; echo "$$unformatted"; exit 1; \
	fi

## check: format check, vet and tests
check: fmt-check vet test

## migrate: convert the CloudWatch dashboards into ./grafana_dashboards
migrate: build
	./$(BIN_DIR)/$(BINARY) migrate --from-folder ./cloudwatch-dashboards/ --output ./grafana_dashboards/

## clean: remove the build output
clean:
	rm -rf $(BIN_DIR)
