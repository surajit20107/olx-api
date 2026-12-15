# list of commands
.PHONY: dev_build run prod_build deploy migrate-up migrate-down

# dev_build command will build the binary for development
dev_build:
	@go build -o bin/api ./cmd/api

# run command will trigger build command then run the binary
run: dev_build
	@./bin/api

# prod_build command will build the binary with optimizations for production
prod_build:
	@go build -trimpath -ldflags "-s -w" -o bin/api ./cmd/api

# deploy command will trigger prod_build command then run the binary
deploy: prod_build
	@./bin/api

# apply the migrations to the database
migrate-up:
	@go run ./cmd/migrate up

# roll back the last migration
migrate-down:
	@go run ./cmd/migrate down