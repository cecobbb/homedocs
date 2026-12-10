.PHONY: dev-backend dev-frontend build-frontend build test clean docker

dev-backend:
	go run ./cmd/homedocs

dev-frontend:
	pnpm --dir web dev

build-frontend:
	pnpm --dir web install --frozen-lockfile
	pnpm --dir web check
	pnpm --dir web build

build: build-frontend
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/homedocs ./cmd/homedocs

test:
	pnpm --dir web check
	go test -v -race ./...

docker:
	docker build -t homedocs:latest .

clean:
	rm -rf bin/
