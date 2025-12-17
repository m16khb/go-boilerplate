package entity

import (
	"time"
)

// UserID 사용자 ID 타입
type UserID string

// UserRole 사용자 역할
type UserRole string

const (
	RoleAdmin  UserRole = "admin"
	RoleMember UserRole = "member"
)

// User 도메인 엔티티
type User struct {
	ID        UserID
	Email     string
	Name      string
	Role      UserRole
	Active    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewUser 새 사용자 생성 (비즈니스 규칙 포함)
func NewUser(id UserID, email, name string) *User {
	now := time.Now()
	return &User{
		ID:        id,
		Email:     email,
		Name:      name,
		Role:      RoleMember,
		Active:    true,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// Deactivate 사용자 비활성화
func (u *User) Deactivate() error {
	u.Active = false
	u.UpdatedAt = time.Now()
	return nil
}

// Activate 사용자 활성화
func (u *User) Activate() {
	u.Active = true
	u.UpdatedAt = time.Now()
}

// UpdateName 이름 변경
func (u *User) UpdateName(name string) {
	u.Name = name
	u.UpdatedAt = time.Now()
}

// PromoteToAdmin 관리자 승급
func (u *User) PromoteToAdmin() {
	u.Role = RoleAdmin
	u.UpdatedAt = time.Now()
}

// IsAdmin 관리자 여부 확인
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}
