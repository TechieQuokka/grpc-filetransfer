.PHONY: proto build server client clean

PROTO_DIR  := proto
GEN_DIR    := gen
SERVER_BIN := bin/server
CLIENT_BIN := bin/client

proto:
	@mkdir -p $(GEN_DIR)/transfer
	protoc \
		--proto_path=$(PROTO_DIR) \
		--go_out=$(GEN_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(GEN_DIR) --go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/transfer/transfer.proto

build: proto
	go build -o $(SERVER_BIN) ./cmd/server
	go build -o $(CLIENT_BIN) ./cmd/client

server: build
	./$(SERVER_BIN)

clean:
	rm -rf bin/ $(GEN_DIR)/

test:
	go test ./...
