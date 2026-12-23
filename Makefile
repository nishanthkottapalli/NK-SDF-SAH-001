.PHONY: build test race vet verify
build:
	mkdir -p bin
	go build -o bin/sah ./cmd/sah
test:
	go test ./...
race:
	go test -race ./...
vet:
	go vet ./...
verify: test race vet build
