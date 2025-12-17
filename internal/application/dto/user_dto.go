package dto

import (
	"go-boilerplate/internal/domain/entity"
)

// ===== Request DTOs =====

// CreateUserRequest 사용자 생성 요청
type CreateUserRequest struct {
	Email string `json:"email" binding:"required,email"`
	Name  string `json:"name" binding:"required,min=2,max=100"`
}

// UpdateUserRequest 사용자 수정 요청
type UpdateUserRequest struct {
	Name string `json:"name" binding:"required,min=2,max=100"`
}

// ===== Response DTOs =====

// UserResponse 사용자 응답
type UserResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	Active    bool   `json:"active"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// ListUsersResponse 사용자 목록 응답
type ListUsersResponse struct {
	Users []*UserResponse `json:"users"`
	Total int             `json:"total"`
}

// ===== 변환 함수 =====

// ToUserResponse 엔티티를 응답 DTO로 변환
func ToUserResponse(user *entity.User) *UserResponse {
	return &UserResponse{
		ID:        string(user.ID),
		Email:     user.Email,
		Name:      user.Name,
		Role:      string(user.Role),
		Active:    user.Active,
		CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt: user.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

// ToUserResponseList 엔티티 목록을 응답 DTO 목록으로 변환
func ToUserResponseList(users []*entity.User) []*UserResponse {
	result := make([]*UserResponse, len(users))
	for i, user := range users {
		result[i] = ToUserResponse(user)
	}
	return result
}
