package errors

import "fmt"

// AppError 애플리케이션 공통 에러 타입
type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	return e.Message
}

// 에러 생성 함수들
func NewNotFound(resource, id string) *AppError {
	return &AppError{
		Code:    "NOT_FOUND",
		Message: fmt.Sprintf("%s with id '%s' not found", resource, id),
	}
}

func NewValidation(message string) *AppError {
	return &AppError{
		Code:    "VALIDATION_ERROR",
		Message: message,
	}
}

func NewConflict(message string) *AppError {
	return &AppError{
		Code:    "CONFLICT",
		Message: message,
	}
}

func NewInternal(message string) *AppError {
	return &AppError{
		Code:    "INTERNAL_ERROR",
		Message: message,
	}
}

// 에러 타입 체크 함수들
func IsNotFound(err error) bool {
	if e, ok := err.(*AppError); ok {
		return e.Code == "NOT_FOUND"
	}
	return false
}

func IsValidation(err error) bool {
	if e, ok := err.(*AppError); ok {
		return e.Code == "VALIDATION_ERROR"
	}
	return false
}

func IsConflict(err error) bool {
	if e, ok := err.(*AppError); ok {
		return e.Code == "CONFLICT"
	}
	return false
}
