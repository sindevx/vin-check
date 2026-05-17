.PHONY: build run worker dev stop tidy fmt lint test-vin

build:
	go build -o bin/vin-server ./cmd/main.go

run:
	GIN_MODE=debug go run ./cmd/main.go

worker:
	WORKER_MODE=true go run ./cmd/main.go

# หยุด process เก่าแล้วรัน API + worker พร้อมกัน
dev: stop build
	@GIN_MODE=debug ./bin/vin-server & echo $$! > .api.pid
	@WORKER_MODE=true ./bin/vin-server & echo $$! > .worker.pid
	@echo "API :8090 + Worker started (PIDs in .api.pid .worker.pid)"

stop:
	@-lsof -ti :8090 | xargs kill -9 2>/dev/null || true
	@-pkill -f "bin/vin-server" 2>/dev/null || true
	@-pkill -f "go run ./cmd/main.go" 2>/dev/null || true
	@rm -f .api.pid .worker.pid

test-vin:
	@go test ./internal/sources/ -run TestBuildUniversalBaseline -count=1 -timeout 10s

tidy:
	go mod tidy

fmt:
	gofmt -w .

lint:
	golangci-lint run ./...
