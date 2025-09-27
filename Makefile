PROTOC = protoc
GO = go

proto:
	$(PROTOC) --go_out=. --go-grpc_out=. proto/*.proto

build:
	$(GO) build -o bin/server ./cmd/server

run:
	$(GO) run ./cmd/server/main.go

test:
	$(GO) test ./... -v

docker-build:
	docker build -t cascade-ranker:latest .

docker-run:
	docker-compose up --build
