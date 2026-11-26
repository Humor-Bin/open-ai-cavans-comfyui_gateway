IMAGE ?= golang:1.25-alpine

.PHONY: fmt test build

fmt:
	docker run --rm -v "$(CURDIR):/src" -w /src $(IMAGE) /usr/local/go/bin/gofmt -w ./cmd ./internal

test:
	docker run --rm -v "$(CURDIR):/src" -w /src $(IMAGE) /usr/local/go/bin/go test ./...

build:
	mkdir -p bin
	docker run --rm -v "$(CURDIR):/src" -w /src -e CGO_ENABLED=0 -e GOOS=linux \
		$(IMAGE) /usr/local/go/bin/go build -trimpath -o bin/comfyui-gateway ./cmd/comfyui-gateway
