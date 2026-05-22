gen-v1:
	@protoc \
	--proto_path=files/protobuf/products/v1 \
	--go_out=pkg/products/api/gen/v1 --go_opt=paths=source_relative \
	--go-grpc_out=pkg/products/api/gen/v1 \
	--go-grpc_opt=paths=source_relative files/protobuf/products/v1/*.proto

gen-v2:
	@protoc \
	--proto_path=files/protobuf/products/v2 \
	--go_out=pkg/products/api/gen/v2 --go_opt=paths=source_relative \
	--go-grpc_out=pkg/products/api/gen/v2 \
	--go-grpc_opt=paths=source_relative files/protobuf/products/v2/*.proto

run:
	@go run main.go

test:
	@go test ./...