package memory

import (
	"context"
	"sync"

	"go-boilerplate/internal/domain/entity"
	"go-boilerplate/internal/domain/repository"
	"go-boilerplate/pkg/errors"
)

// userRepository 메모리 기반 레포지토리 구현체 (LSP: 인터페이스 완벽 구현)
type userRepository struct {
	mu    sync.RWMutex
	users map[entity.UserID]*entity.User
}

// NewUserRepository 메모리 레포지토리 생성자
func NewUserRepository() repository.UserRepository {
	return &userRepository{
		users: make(map[entity.UserID]*entity.User),
	}
}

// Create 사용자 생성
func (r *userRepository) Create(ctx context.Context, user *entity.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// 복사본 저장 (원본 변경 방지)
	userCopy := *user
	r.users[user.ID] = &userCopy
	return nil
}

// FindByID ID로 사용자 조회
func (r *userRepository) FindByID(ctx context.Context, id entity.UserID) (*entity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return nil, errors.NewNotFound("user", string(id))
	}

	// 복사본 반환
	userCopy := *user
	return &userCopy, nil
}

// FindByEmail 이메일로 사용자 조회
func (r *userRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, user := range r.users {
		if user.Email == email {
			userCopy := *user
			return &userCopy, nil
		}
	}

	return nil, errors.NewNotFound("user", email)
}

// FindAll 모든 사용자 조회
func (r *userRepository) FindAll(ctx context.Context) ([]*entity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*entity.User, 0, len(r.users))
	for _, user := range r.users {
		userCopy := *user
		result = append(result, &userCopy)
	}

	return result, nil
}

// Update 사용자 정보 수정
func (r *userRepository) Update(ctx context.Context, user *entity.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.users[user.ID]; !exists {
		return errors.NewNotFound("user", string(user.ID))
	}

	userCopy := *user
	r.users[user.ID] = &userCopy
	return nil
}

// Delete 사용자 삭제
func (r *userRepository) Delete(ctx context.Context, id entity.UserID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.users[id]; !exists {
		return errors.NewNotFound("user", string(id))
	}

	delete(r.users, id)
	return nil
}
