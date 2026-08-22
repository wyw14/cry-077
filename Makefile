.PHONY: run build test race vet verify web-install web-dev web-test web-build clean

run:
	go run ./cmd/server

build:
	go build ./...

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...

web-install:
	cd web && npm ci

web-dev:
	cd web && npm run dev

web-test:
	cd web && npm test

web-build:
	cd web && npm run build

verify: build test race vet web-test web-build

clean:
	go clean -testcache
	rm -rf web/dist web/coverage

