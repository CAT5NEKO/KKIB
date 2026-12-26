.PHONY: dev-api dev-web test check build

dev-api:
	cd backend && API_ADDR=127.0.0.1:8080 PUBLIC_ORIGIN=http://127.0.0.1:5173 go run ./cmd/api

dev-web:
	@if [ "$$NODE_ENV" = "production" ] || [ "$$NETLIFY" = "true" ] || [ "$$CI" = "true" ]; then echo "refusing local frontend in production environment"; exit 1; fi
	@if [ "$$ALLOW_LAN" = "1" ]; then cd frontend && pnpm exec vp dev --host 0.0.0.0; else cd frontend && pnpm exec vp dev --host 127.0.0.1; fi

test:
	cd backend && go test ./...
	cd frontend && pnpm test

check:
	cd backend && test -z "$$(gofmt -l .)" && go vet ./... && go test ./...
	cd frontend && pnpm check

build:
	cd backend && go build ./...
	cd frontend && pnpm build
