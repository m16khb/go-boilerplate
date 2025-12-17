// pkg/logger/logger.go
package logger

import (
	"os"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"go-boilerplate/config"
)

var (
	// L 글로벌 로거 인스턴스
	L *zap.Logger
	// S 글로벌 Sugar 로거 (printf 스타일)
	S *zap.SugaredLogger
)

// Init 로거 초기화
func Init(cfg *config.LoggingConfig) error {
	var err error
	L, err = newLogger(cfg)
	if err != nil {
		return err
	}
	S = L.Sugar()
	return nil
}

// newLogger 설정에 따른 로거 생성
func newLogger(cfg *config.LoggingConfig) (*zap.Logger, error) {
	// 로그 레벨 설정
	level := parseLevel(cfg.Level)

	// 인코더 설정
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "timestamp",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "message",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// 콘솔 모드인 경우 컬러 출력
	if cfg.Format == "console" {
		encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	// 인코더 선택
	var encoder zapcore.Encoder
	if cfg.Format == "json" {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	} else {
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	}

	// 출력 대상 설정
	var writeSyncer zapcore.WriteSyncer
	switch cfg.Output {
	case "file":
		file, err := os.OpenFile(cfg.FilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, err
		}
		writeSyncer = zapcore.AddSync(file)
	default:
		writeSyncer = zapcore.AddSync(os.Stdout)
	}

	// 코어 생성
	core := zapcore.NewCore(encoder, writeSyncer, level)

	// 로거 생성 (caller 정보 포함)
	logger := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(0))

	return logger, nil
}

// parseLevel 문자열을 zap 레벨로 변환
func parseLevel(level string) zapcore.Level {
	switch strings.ToLower(level) {
	case "debug":
		return zapcore.DebugLevel
	case "info":
		return zapcore.InfoLevel
	case "warn", "warning":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	case "fatal":
		return zapcore.FatalLevel
	default:
		return zapcore.InfoLevel
	}
}

// Sync 로거 버퍼 플러시 (defer로 호출)
func Sync() {
	if L != nil {
		_ = L.Sync()
	}
}

// ===== 편의 함수들 =====

// Debug 디버그 로그
func Debug(msg string, fields ...zap.Field) {
	L.Debug(msg, fields...)
}

// Info 정보 로그
func Info(msg string, fields ...zap.Field) {
	L.Info(msg, fields...)
}

// Warn 경고 로그
func Warn(msg string, fields ...zap.Field) {
	L.Warn(msg, fields...)
}

// Error 에러 로그
func Error(msg string, fields ...zap.Field) {
	L.Error(msg, fields...)
}

// Fatal 치명적 에러 로그 (프로그램 종료)
func Fatal(msg string, fields ...zap.Field) {
	L.Fatal(msg, fields...)
}

// With 필드가 추가된 새 로거 반환
func With(fields ...zap.Field) *zap.Logger {
	return L.With(fields...)
}

// ===== 자주 사용하는 필드 헬퍼 =====

// String 문자열 필드
func String(key, val string) zap.Field {
	return zap.String(key, val)
}

// Int 정수 필드
func Int(key string, val int) zap.Field {
	return zap.Int(key, val)
}

// Bool 불리언 필드
func Bool(key string, val bool) zap.Field {
	return zap.Bool(key, val)
}

// Err 에러 필드
func Err(err error) zap.Field {
	return zap.Error(err)
}

// Any 임의 타입 필드
func Any(key string, val interface{}) zap.Field {
	return zap.Any(key, val)
}
