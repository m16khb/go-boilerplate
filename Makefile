# Makefile - 중규모 Go 프로젝트
.PHONY: dev run build test clean help lint swagger docker-up docker-down docker-logs install-tools

# 기본 변수
APP_NAME=server
BUILD_DIR=bin
GO_FILES=$(shell find . -name '*.go' -not -path './vendor/*')

# ===== 도움말 =====
help:
	@echo "사용 가능한 명령어:"
	@echo ""
	@echo "  개발:"
	@echo "    make dev          - 개발 모드로 실행"
	@echo "    make run          - 일반 실행"
	@echo "    make build        - 바이너리 빌드"
	@echo "    make build-linux  - Linux용 바이너리 빌드"
	@echo ""
	@echo "  Docker:"
	@echo "    make docker-up    - Docker Compose 실행"
	@echo "    make docker-down  - Docker Compose 종료"
	@echo "    make docker-logs  - Docker 로그 보기"
	@echo "    make docker-build - Docker 이미지 빌드"
	@echo ""
	@echo "  품질:"
	@echo "    make test         - 테스트 실행"
	@echo "    make test-cover   - 테스트 커버리지"
	@echo "    make lint         - 린트 실행"
	@echo "    make fmt          - 코드 포맷팅"
	@echo ""
	@echo "  문서:"
	@echo "    make swagger      - Swagger 문서 생성"
	@echo ""
	@echo "  유틸리티:"
	@echo "    make tidy         - 의존성 정리"
	@echo "    make clean        - 빌드 파일 삭제"
	@echo "    make install-tools - 개발 도구 설치"

# ===== 개발 =====

## dev: 개발 모드로 실행
dev:
	@echo "🚀 Starting development server..."
	@go run cmd/api/main.go

## run: 일반 실행 (환경변수 설정 가능)
run:
	@go run cmd/api/main.go

## build: 바이너리 빌드
build:
	@echo "🔨 Building..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BUILD_DIR)/$(APP_NAME) cmd/api/main.go
	@echo "✅ Build complete: $(BUILD_DIR)/$(APP_NAME)"

## build-linux: Linux용 바이너리 빌드
build-linux:
	@echo "🔨 Building for Linux..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BUILD_DIR)/$(APP_NAME)-linux cmd/api/main.go
	@echo "✅ Build complete: $(BUILD_DIR)/$(APP_NAME)-linux"

# ===== Docker =====

## docker-up: Docker Compose 실행 (로컬 인프라만)
docker-up:
	@echo "🐳 Starting Docker containers..."
	docker-compose up -d db redis adminer
	@echo "✅ Services started:"
	@echo "   - PostgreSQL: localhost:5432"
	@echo "   - Redis: localhost:6379"
	@echo "   - Adminer: http://localhost:8081"

## docker-down: Docker Compose 종료
docker-down:
	@echo "🛑 Stopping Docker containers..."
	docker-compose down
	@echo "✅ Containers stopped"

## docker-logs: Docker 로그 보기
docker-logs:
	docker-compose logs -f

## docker-build: Docker 이미지 빌드
docker-build:
	@echo "🐳 Building Docker image..."
	docker build -f deployments/docker/Dockerfile -t $(APP_NAME):latest --target production .
	@echo "✅ Image built: $(APP_NAME):latest"

## docker-all: Docker Compose 전체 실행 (API 포함)
docker-all:
	@echo "🐳 Starting all containers..."
	docker-compose up -d
	@echo "✅ All services started"

# ===== 테스트 =====

## test: 테스트 실행
test:
	@echo "🧪 Running tests..."
	go test -v ./...

## test-cover: 테스트 커버리지
test-cover:
	@echo "🧪 Running tests with coverage..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "✅ Coverage report: coverage.html"

## test-race: 레이스 컨디션 검사
test-race:
	@echo "🧪 Running tests with race detector..."
	go test -race ./...

# ===== 품질 =====

## lint: 린트 실행
lint:
	@echo "🔍 Running linters..."
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run ./...; \
	else \
		echo "❌ golangci-lint not installed. Run: make install-tools"; \
		exit 1; \
	fi

## fmt: 코드 포맷팅
fmt:
	@echo "🎨 Formatting code..."
	gofmt -s -w $(GO_FILES)
	goimports -w $(GO_FILES)
	@echo "✅ Code formatted"

## vet: go vet 실행
vet:
	@echo "🔍 Running go vet..."
	go vet ./...

# ===== 문서 =====

## swagger: Swagger 문서 생성
swagger:
	@echo "📚 Generating Swagger docs..."
	@if command -v swag > /dev/null; then \
		swag init -g cmd/api/main.go -o docs; \
		echo "✅ Swagger docs generated: docs/"; \
	else \
		echo "❌ swag not installed. Run: make install-tools"; \
		exit 1; \
	fi

# ===== 유틸리티 =====

## tidy: 의존성 정리
tidy:
	@echo "📦 Tidying dependencies..."
	go mod tidy
	@echo "✅ Dependencies tidied"

## clean: 빌드 파일 삭제
clean:
	@echo "🧹 Cleaning..."
	rm -rf $(BUILD_DIR)
	rm -rf tmp
	rm -f coverage.out coverage.html
	@echo "✅ Clean complete"

## install-tools: 개발 도구 설치
install-tools:
	@echo "🔧 Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/air-verse/air@latest
	go install golang.org/x/tools/cmd/goimports@latest
	@echo "✅ Tools installed:"
	@echo "   - golangci-lint"
	@echo "   - swag"
	@echo "   - air"
	@echo "   - goimports"

## air: air로 핫 리로드 실행
air:
	@echo "🔥 Starting with hot reload..."
	@if command -v air > /dev/null; then \
		air -c .air.toml; \
	else \
		echo "❌ air not installed. Run: make install-tools"; \
		exit 1; \
	fi
