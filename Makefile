.PHONY: build run test clean lint

build:
	go build -o bin/server ./cmd/server

run: build
	./bin/server

test:
	go test -v ./...

clean:
	rm -rf bin/

lint:
	golangci-lint run

tidy:
	go mod tidy
