.PHONY: build test race vet verify
build:
	mkdir -p bin
	go build -mod=mod -o bin/sah ./cmd/sah
test:
	go test -mod=mod ./...
race:
	go test -mod=mod -race ./...
vet:
	go vet -mod=mod ./...
verify: test race vet build
