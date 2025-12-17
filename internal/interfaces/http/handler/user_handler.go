package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-boilerplate/internal/application/dto"
	"go-boilerplate/internal/application/usecase"
	"go-boilerplate/pkg/errors"
)

// UserHandler 사용자 HTTP 핸들러
type UserHandler struct {
	userUseCase usecase.UserUseCase // 인터페이스에 의존 (DIP)
}

// NewUserHandler 핸들러 생성자 (의존성 주입)
func NewUserHandler(userUseCase usecase.UserUseCase) *UserHandler {
	return &UserHandler{
		userUseCase: userUseCase,
	}
}

// RegisterRoutes 라우트 등록
func (h *UserHandler) RegisterRoutes(rg *gin.RouterGroup) {
	users := rg.Group("/users")
	{
		users.POST("", h.Create)
		users.GET("", h.GetAll)
		users.GET("/:id", h.GetByID)
		users.PUT("/:id", h.Update)
		users.DELETE("/:id", h.Delete)
	}
}

// Create 사용자 생성
// @Summary 사용자 생성
// @Tags users
// @Accept json
// @Produce json
// @Param request body dto.CreateUserRequest true "사용자 생성 요청"
// @Success 201 {object} dto.UserResponse
// @Router /api/v1/users [post]
func (h *UserHandler) Create(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, errors.NewValidation(err.Error()))
		return
	}

	user, err := h.userUseCase.CreateUser(c.Request.Context(), req)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    user,
	})
}

// GetAll 모든 사용자 조회
// @Summary 모든 사용자 조회
// @Tags users
// @Produce json
// @Success 200 {object} dto.ListUsersResponse
// @Router /api/v1/users [get]
func (h *UserHandler) GetAll(c *gin.Context) {
	result, err := h.userUseCase.GetAllUsers(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result,
	})
}

// GetByID ID로 사용자 조회
// @Summary ID로 사용자 조회
// @Tags users
// @Produce json
// @Param id path string true "사용자 ID"
// @Success 200 {object} dto.UserResponse
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	user, err := h.userUseCase.GetUser(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    user,
	})
}

// Update 사용자 수정
// @Summary 사용자 수정
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "사용자 ID"
// @Param request body dto.UpdateUserRequest true "사용자 수정 요청"
// @Success 200 {object} dto.UserResponse
// @Router /api/v1/users/{id} [put]
func (h *UserHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, errors.NewValidation(err.Error()))
		return
	}

	user, err := h.userUseCase.UpdateUser(c.Request.Context(), id, req)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    user,
	})
}

// Delete 사용자 삭제
// @Summary 사용자 삭제
// @Tags users
// @Param id path string true "사용자 ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/users/{id} [delete]
func (h *UserHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	if err := h.userUseCase.DeleteUser(c.Request.Context(), id); err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "user deleted successfully",
	})
}

// respondError 에러 응답 헬퍼
func respondError(c *gin.Context, err error) {
	status := http.StatusInternalServerError

	switch {
	case errors.IsNotFound(err):
		status = http.StatusNotFound
	case errors.IsValidation(err):
		status = http.StatusBadRequest
	case errors.IsConflict(err):
		status = http.StatusConflict
	}

	c.JSON(status, gin.H{
		"success": false,
		"error":   err.Error(),
	})
}
