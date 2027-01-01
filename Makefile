STATICCHECK = go run honnef.co/go/tools/cmd/staticcheck@v0.8.2
GOVULNCHECK = go run golang.org/x/vuln/cmd/govulncheck@v1.11.0

.PHONY: help setup dev watch-css watch-app generate fmt check test audit build

help: ## List the commands
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "%-10s %s\n", $$1, $$2}'

setup: ## Install the CSS tools and create .env.local with a new secret
	pnpm install
	@test -f .env.local || { umask 077; sed "s/^SESSION_SECRET=$$/SESSION_SECRET=$$(openssl rand -hex 32)/" .env.example > .env.local; echo "Created .env.local"; }

dev: ## Run the app, rebuilt and restarted on every change
	@$(MAKE) -j2 watch-css watch-app

watch-css:
	pnpm watch:css

watch-app:
	go tool templ generate --watch --watch-pattern='(.+\.(go|templ|sql|css|js)$$)|(.+_templ\.txt$$)' --ignore-pattern='node_modules' --cmd="go run ."

generate: ## Regenerate the templ views, the sqlc queries, the CSS and htmx
	go generate ./...
	pnpm build

fmt: ## Format the Go and templ files
	go tool templ fmt internal
	gofmt -w $$(git ls-files -co --exclude-standard '*.go')

check: ## What the CI runs: format, vet, staticcheck, tests
	@out=$$(gofmt -l $$(git ls-files -co --exclude-standard '*.go')); test -z "$$out" || { echo "Not formatted, run make fmt: $$out"; exit 1; }
	go vet ./...
	$(STATICCHECK) ./...
	go test ./...

test: ## Run the tests
	go test ./...

audit: ## Look for known vulnerabilities in the dependencies
	$(GOVULNCHECK) ./...

build: ## Build bin/app, one file with everything in it
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/app .
