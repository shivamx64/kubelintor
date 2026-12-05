BINARY=kubelintor

.PHONY: build run test vet fmt clean

build:
	go build -o bin/$(BINARY) .

run:
	go run . --help

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

clean:
	rm -rf bin/