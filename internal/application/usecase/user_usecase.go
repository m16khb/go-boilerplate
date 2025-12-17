package usecase

import (
	"context"

	"github.com/google/uuid"

	"go-boilerplate/internal/application/dto"
	"go-boilerplate/internal/domain/entity"
	"go-boilerplate/internal/domain/repository"
	"go-boilerplate/pkg/errors"
)

// UserUseCase 사용자 유스케이스 인터페이스
type UserUseCase interface {
	CreateUser(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error)
	GetUser(ctx context.Context, id string) (*dto.UserResponse, error)
	GetAllUsers(ctx context.Context) (*dto.ListUsersResponse, error)
	UpdateUser(ctx context.Context, id string, req dto.UpdateUserRequest) (*dto.UserResponse, error)
	DeleteUser(ctx context.Context, id string) error
}

// userUseCase 유스케이스 구현체
type userUseCase struct {
	userRepo repository.UserRepository // 인터페이스에 의존 (DIP)
}

// NewUserUseCase 유스케이스 생성자 (의존성 주입)
func NewUserUseCase(userRepo repository.UserRepository) UserUseCase {
	return &userUseCase{
		userRepo: userRepo,
	}
}

// CreateUser 사용자 생성
func (uc *userUseCase) CreateUser(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error) {
	// 이메일 중복 체크
	existing, err := uc.userRepo.FindByEmail(ctx, req.Email)
	if err != nil && !errors.IsNotFound(err) {
		return nil, errors.NewInternal("failed to check existing user")
	}
	if existing != nil {
		return nil, errors.NewConflict("email already exists")
	}

	// 새 ID 생성
	id := entity.UserID(uuid.New().String())

	// 도메인 엔티티 생성
	user := entity.NewUser(id, req.Email, req.Name)

	// 저장
	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, errors.NewInternal("failed to create user")
	}

	return dto.ToUserResponse(user), nil
}

// GetUser 사용자 조회
func (uc *userUseCase) GetUser(ctx context.Context, id string) (*dto.UserResponse, error) {
	user, err := uc.userRepo.FindByID(ctx, entity.UserID(id))
	if err != nil {
		return nil, err
	}
	return dto.ToUserResponse(user), nil
}

// GetAllUsers 모든 사용자 조회
func (uc *userUseCase) GetAllUsers(ctx context.Context) (*dto.ListUsersResponse, error) {
	users, err := uc.userRepo.FindAll(ctx)
	if err != nil {
		return nil, errors.NewInternal("failed to get users")
	}

	return &dto.ListUsersResponse{
		Users: dto.ToUserResponseList(users),
		Total: len(users),
	}, nil
}

// UpdateUser 사용자 수정
func (uc *userUseCase) UpdateUser(ctx context.Context, id string, req dto.UpdateUserRequest) (*dto.UserResponse, error) {
	user, err := uc.userRepo.FindByID(ctx, entity.UserID(id))
	if err != nil {
		return nil, err
	}

	// 도메인 메서드로 업데이트
	user.UpdateName(req.Name)

	if err := uc.userRepo.Update(ctx, user); err != nil {
		return nil, errors.NewInternal("failed to update user")
	}

	return dto.ToUserResponse(user), nil
}

// DeleteUser 사용자 삭제
func (uc *userUseCase) DeleteUser(ctx context.Context, id string) error {
	// 존재 여부 확인
	_, err := uc.userRepo.FindByID(ctx, entity.UserID(id))
	if err != nil {
		return err
	}

	return uc.userRepo.Delete(ctx, entity.UserID(id))
}
