package api

import (
	"net/http"
	"strconv"

	"github.com/0x2e/fusion/auth"
	"github.com/0x2e/fusion/model"
	"github.com/0x2e/fusion/repo"
	"github.com/labstack/echo/v4"
)

type AdminAPI struct {
	userRepo *repo.User
}

func NewAdminAPI(userRepo *repo.User) *AdminAPI {
	return &AdminAPI{userRepo: userRepo}
}

// AdminMiddleware checks if current user is admin
func AdminMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if !IsCurrentUserAdmin(c) {
			return echo.NewHTTPError(http.StatusForbidden, "Admin access required")
		}
		return next(c)
	}
}

type UserResponse struct {
	ID         uint    `json:"id"`
	Username   string  `json:"username"`
	IsAdmin    bool    `json:"is_admin"`
	WorkflowID *string `json:"workflow_id"`
	CreatedAt  string  `json:"created_at"`
}

type UserListResponse struct {
	Users []UserResponse `json:"users"`
}

func (a *AdminAPI) ListUsers(c echo.Context) error {
	users, err := a.userRepo.List()
	if err != nil {
		return err
	}

	resp := make([]UserResponse, len(users))
	for i, u := range users {
		resp[i] = UserResponse{
			ID:         u.ID,
			Username:   u.Username,
			IsAdmin:    u.IsAdmin,
			WorkflowID: u.WorkflowID,
			CreatedAt:  u.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	return c.JSON(http.StatusOK, UserListResponse{Users: resp})
}

func (a *AdminAPI) GetUser(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid ID")
	}

	user, err := a.userRepo.Get(uint(id))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, UserResponse{
		ID:         user.ID,
		Username:   user.Username,
		IsAdmin:    user.IsAdmin,
		WorkflowID: user.WorkflowID,
		CreatedAt:  user.CreatedAt.Format("2006-01-02T15:04:05Z"),
	})
}

type CreateUserRequest struct {
	Username   string  `json:"username" validate:"required"`
	Password   string  `json:"password" validate:"required"`
	IsAdmin    bool    `json:"is_admin"`
	WorkflowID *string `json:"workflow_id"`
}

func (a *AdminAPI) CreateUser(c echo.Context) error {
	var req CreateUserRequest
	if err := bindAndValidate(&req, c); err != nil {
		return err
	}

	// Hash password
	passwordHash, err := auth.HashPasswordBcrypt(req.Password)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid password")
	}

	user := &model.User{
		Username:     req.Username,
		PasswordHash: passwordHash,
		IsAdmin:      req.IsAdmin,
		WorkflowID:   req.WorkflowID,
	}

	if err := a.userRepo.Create(user); err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, UserResponse{
		ID:         user.ID,
		Username:   user.Username,
		IsAdmin:    user.IsAdmin,
		WorkflowID: user.WorkflowID,
		CreatedAt:  user.CreatedAt.Format("2006-01-02T15:04:05Z"),
	})
}

type UpdateUserRequest struct {
	Password   *string `json:"password"`
	IsAdmin    *bool   `json:"is_admin"`
	WorkflowID *string `json:"workflow_id"`
}

func (a *AdminAPI) UpdateUser(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid ID")
	}

	var req UpdateUserRequest
	if err := bindAndValidate(&req, c); err != nil {
		return err
	}

	user := &model.User{}

	if req.Password != nil && *req.Password != "" {
		passwordHash, err := auth.HashPasswordBcrypt(*req.Password)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "Invalid password")
		}
		user.PasswordHash = passwordHash
	}

	if req.IsAdmin != nil {
		user.IsAdmin = *req.IsAdmin
	}

	if req.WorkflowID != nil {
		user.WorkflowID = req.WorkflowID
	}

	if err := a.userRepo.Update(uint(id), user); err != nil {
		return err
	}

	// Get updated user
	updatedUser, err := a.userRepo.Get(uint(id))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, UserResponse{
		ID:         updatedUser.ID,
		Username:   updatedUser.Username,
		IsAdmin:    updatedUser.IsAdmin,
		WorkflowID: updatedUser.WorkflowID,
		CreatedAt:  updatedUser.CreatedAt.Format("2006-01-02T15:04:05Z"),
	})
}

func (a *AdminAPI) DeleteUser(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid ID")
	}

	// Prevent deleting self
	currentUserID := GetCurrentUserID(c)
	if currentUserID == uint(id) {
		return echo.NewHTTPError(http.StatusBadRequest, "Cannot delete yourself")
	}

	if err := a.userRepo.Delete(uint(id)); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}
