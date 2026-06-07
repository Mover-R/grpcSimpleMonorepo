.PHONY: proto

proto-gen:
	protoc \
	  --proto_path=proto \
	  --go_out=gen --go_opt=paths=source_relative \
	  --go-grpc_out=gen --go-grpc_opt=paths=source_relative \
	  proto/s1/s1.proto \
	  proto/s2/s2.proto \
	  proto/s3/s3.proto

start-services:
	docker-compose \
	-f ./infra/docker-compose.yaml \
	up --build

down-services:
	docker-compose \
	-f ./infra/docker-compose.yaml \
	down
