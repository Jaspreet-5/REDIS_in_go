.PHONY: run build

build:
	@go build -o bin/main ./cmd/server


run: build
	@./bin/main