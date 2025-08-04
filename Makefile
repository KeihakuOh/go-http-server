.PHONY: build run test bench clean

build:
	go build -o bin/server cmd/server/main.go

run: build
	./bin/server

test:
	go test -v -race -cover ./...

bench:
	go test -bench=. -benchmem ./...

clean:
	rm -rf bin/ *.out

fmt:
	go fmt ./...
	gofmt -s -w .

lint:
	golangci-lint run

deps:
	go mod download
	go mod tidy
