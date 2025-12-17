# deployments/docker/Dockerfile
# 멀티스테이지 빌드

# ===== 개발 스테이지 =====
FROM golang:1.23-alpine AS development

WORKDIR /app

# 핫 리로드용 air 설치
RUN go install github.com/air-verse/air@latest

# 의존성 캐시를 위해 go.mod, go.sum 먼저 복사
COPY go.mod go.sum ./
RUN go mod download

# 소스 코드 복사
COPY . .

# air로 핫 리로드 실행
CMD ["air", "-c", ".air.toml"]

# ===== 빌드 스테이지 =====
FROM golang:1.23-alpine AS builder

WORKDIR /app

# 빌드 도구 설치
RUN apk add --no-cache git

# 의존성 다운로드
COPY go.mod go.sum ./
RUN go mod download

# 소스 코드 복사
COPY . .

# 바이너리 빌드
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w" \
    -o /app/bin/server \
    ./cmd/api/main.go

# ===== 프로덕션 스테이지 =====
FROM alpine:3.19 AS production

# 타임존 및 CA 인증서 설치
RUN apk add --no-cache ca-certificates tzdata

# 비 root 사용자 생성
RUN adduser -D -g '' appuser

WORKDIR /app

# 빌더에서 바이너리 복사
COPY --from=builder /app/bin/server .
COPY --from=builder /app/config/config.yaml ./config/

# 비 root 사용자로 실행
USER appuser

# 헬스체크
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:38080/health || exit 1

EXPOSE 38080

CMD ["./server"]
