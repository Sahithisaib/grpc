PROTO_DIR=proto
GEN_DIR=gen
PROTO_FILES=$(PROTO_DIR)/user/v1/user.proto

proto:
	mkdir -p $(GEN_DIR)
	protoc \
	  --go_out=$(GEN_DIR) --go_opt=paths=source_relative \
	  --go-grpc_out=$(GEN_DIR) --go-grpc_opt=paths=source_relative \
	  $(PROTO_FILES)

tidy:
	go mod tidy

run:
	go run ./cmd/user-svc

docker-build:
	docker build -t microdemo-user-svc .

docker-up:
	docker compose up --build
