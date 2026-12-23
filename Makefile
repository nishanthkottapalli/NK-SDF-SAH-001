.PHONY: build test race vet verify
COMMANDS := sah sah-policy sah-backup sah-metrics sah-verify
build:
	mkdir -p bin
	set -e; for cmd in $(COMMANDS); do go build -mod=mod -o bin/$$cmd ./cmd/$$cmd; done
test:
	go test -mod=mod ./...
race:
	go test -mod=mod -race ./...
vet:
	go vet -mod=mod ./...
verify: test race vet build
