package repository

import (
	"context"
	"go-boilerplate/internal/domain/entity"
)

// UserRepository 사용자 레포지토리 인터페이스 (DIP: 추상화에 의존)
type UserRepository interface {
	// Create 사용자 생성
	Create(ctx context.Context, user *entity.User) error

	// FindByID ID로 사용자 조회
	FindByID(ctx context.Context, id entity.UserID) (*entity.User, error)

	// FindByEmail 이메일로 사용자 조회
	FindByEmail(ctx context.Context, email string) (*entity.User, error)

	// FindAll 모든 사용자 조회
	FindAll(ctx context.Context) ([]*entity.User, error)

	// Update 사용자 정보 수정
	Update(ctx context.Context, user *entity.User) error

	// Delete 사용자 삭제
	Delete(ctx context.Context, id entity.UserID) error
}
