
all: api

api: ./cmd/api/main.go
	go run ./cmd/api

build: ./cmd/api/main.go
	go build ./cmd/api

dev: .air.toml
	air

