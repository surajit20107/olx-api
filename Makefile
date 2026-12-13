# list of commands
.PHONY: build run

build:
	@go build -o bin/api ./cmd/api

# run command will trigger build command then run the binary
run: build
	@./bin/api