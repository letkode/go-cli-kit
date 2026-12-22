# Everything runs in Docker: you only need Docker installed.
GO_IMAGE ?= golang:1.23
RUN_GO    = docker run --rm -u $(shell id -u):$(shell id -g) -e HOME=/tmp -e GOFLAGS=-buildvcs=false \
            -v "$(CURDIR)":/src -w /src $(GO_IMAGE)

.PHONY: test vet

test: ## unit tests
	$(RUN_GO) go test -race ./...

vet:
	$(RUN_GO) go vet ./...
