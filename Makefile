.PHONY: default ci lint test yaegi_test vendor clean generate tidy spell vulncheck build

export GO111MODULE=on

# Dev tools live in their own module: the Traefik plugin catalog refuses a
# plugin whose go.mod depends on github.com/traefik/yaegi (see #96).
TOOL := go tool -modfile=tools/go.mod

default: spell lint build test

ci: tidy generate default vulncheck

lint:
	$(TOOL) goreleaser check
	$(TOOL) golangci-lint run

test:
	go test -race -cover ./...

yaegi_test:
	$(TOOL) yaegi test .

vendor:
	go mod vendor

clean:
	rm -rf ./vendor

generate:
	go generate ./...

tidy:
	go mod tidy
	cd tools && go mod tidy

spell:
	$(TOOL) misspell -error -locale=US -w **.md

vulncheck:
	$(TOOL) govulncheck ./...

build:
	$(TOOL) goreleaser build --clean --single-target --snapshot

