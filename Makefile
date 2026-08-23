.PHONY: setup build test run dev-web

setup:
	cd web && npm install

build:
	cd web && npm run build

test:
	GOCACHE=/tmp/workshop-wizard-go-cache go test ./...
	cd web && npm run typecheck

run: build
	go run ./cmd/server

dev-web:
	cd web && npm run dev
