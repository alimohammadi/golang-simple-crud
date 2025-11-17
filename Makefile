build:
	@go build -o bin/wingo-streaming

run: build
	@./bin/wingo-streaming

test:
	@go test -v ./...