install:
	go mod download

run:
	go run cmd/recording-service/main.go

download:
	go get -u gitlab.com/heex/backend/protobuf-generated/go