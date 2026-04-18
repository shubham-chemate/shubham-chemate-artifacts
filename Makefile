GO := docker run --rm -v $(PWD):/app -v shubham-chemate-artifacts-gomodcache:/go/pkg/mod -w /app golang:1.24-alpine go

.PHONY: build tidy clean

build:
	$(GO) run ./cmd/build

tidy:
	$(GO) mod tidy

clean:
	rm -rf dist
