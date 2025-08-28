BINARY_NAME=url-short

build:
	GOARCH=amd64 GOOS=darwin go build -o ./target/${BINARY_NAME}-mac cmd/server/main.go

run:
	go run ./cmd/server

clean:
	go clean
	rm ./target/${BINARY_NAME}-mac

test:
	go test