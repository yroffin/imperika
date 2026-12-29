.PHONY: setup build run demo dev dev-server dev-front contract check check-go check-web image

# The version shown in the game (ADR 0006), given to Vite.
WITH_VERSION = version=$$(../scripts/version.sh) && VITE_APP_VERSION="$$version"

AIR = go run github.com/air-verse/air@v1.68.0

# The superuser of /_/ in dev_data/, and nowhere else: its password is known to all (ADR 0030).
DEV_SUPERUSER = admin@example.com adminadmin

# The settings of .env, or the demo without them.
WITH_SETTINGS = if test -f .env; then set -a; . ./.env; set +a; else export DEMO=1; fi

setup: ## once, after cloning
	go mod tidy
	cd web && npm ci

build: ## the web app, then the binary that embeds it
	cd web && $(WITH_VERSION) npm run build
	go build -o bin/imperika .

run: build ## with the settings of .env
	set -a; . ./.env; set +a; ./bin/imperika serve --http 127.0.0.1:8090

demo: build ## http://localhost:8090, a password login, no provider
	DEMO=1 ./bin/imperika serve --dir demo_data --http 127.0.0.1:8090

dev: ## http://localhost:5173, page and server reloaded on each change (demo without .env)
	$(MAKE) --no-print-directory -j2 dev-server dev-front

dev-server: # part of `make dev`: the world is in dev_data/, delete it to start a new one. The pages are those of Vite, not of an old build
	rm -f web/dist/index.html
	-go build -o bin/imperika . && ./bin/imperika superuser upsert $(DEV_SUPERUSER) --dir dev_data
	$(WITH_SETTINGS); $(AIR) -c .air.toml

dev-front: # part of `make dev`; keeps the messages of the server on screen
	cd web && $(WITH_VERSION) npm run dev -- --clearScreen false

contract: ## the TypeScript types of the pages, from those of the server
	UPDATE_CONTRACT=1 go test -count=1 ./internal/infrastructure/contract

check: check-go check-web ## the gate

check-go:
	@test -z "$$(gofmt -l main.go main_test.go config internal migrations scripts web/embed.go)" || { gofmt -l main.go main_test.go config internal migrations scripts web/embed.go; exit 1; }
	go vet ./...
	GOGC=800 go test $$(go list ./... | grep -v '/internal/domain$$')
	GOGC=800 go test ./internal/domain

check-web:
	cd web && npm run check

image: ## the container, as the CI builds it
	docker build --build-arg APP_VERSION="$$(scripts/version.sh)" -t imperika .
