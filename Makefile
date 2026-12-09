.PHONY: dev test build web clean docker

BIN := bin/nakaban

# Go server on :8080 proxying the UI to the Vite dev server (HMR) on :5173.
# Vite in turn proxies /api, /files and /mcp back to :8080, so open either port.
dev: web/dist/index.html
	@trap 'kill 0' EXIT; \
	(cd web && npm run dev) & \
	NAKABAN_DEV_PROXY=http://localhost:5173 NAKABAN_DATA_DIR=data go run ./cmd/nakaban serve

test:
	go vet ./...
	go test ./...
	cd web && npm run check

web:
	cd web && npm run build

build: web
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o $(BIN) ./cmd/nakaban

# go:embed needs web/dist to exist; a placeholder is enough for dev and tests.
web/dist/index.html:
	mkdir -p web/dist
	echo '<!doctype html><p>Run make web to build the UI.</p>' > $@

docker:
	docker build -t nakaban .

clean:
	rm -rf bin web/dist
