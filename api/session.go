package api

import (
	"errors"
	"net/http"

	"github.com/0x2e/fusion/auth"
	"github.com/0x2e/fusion/model"
	"github.com/0x2e/fusion/repo"
	"github.com/labstack/echo-contrib/session"
	"github.com/labstack/echo/v4"
)

type Session struct {
	PasswordHash    *auth.HashedPassword // Keep for backward compatibility (single password mode)
	UseSecureCookie bool
	userRepo        *repo.User
}

func NewSession(userRepo *repo.User, passwordHash *auth.HashedPassword, useSecureCookie bool) *Session {
	return &Session{
		PasswordHash:    passwordHash,
		UseSecureCookie: useSecureCookie,
		userRepo:        userRepo,
	}
}

// sessionKeyName is the name of the key in the session store, and it's also the
// client-visible name of the HTTP cookie for the session.
const sessionKeyName = "session-token"
const sessionUserIDKey = "user_id"
const sessionIsAdminKey = "is_admin"

func (s *Session) Create(c echo.Context) error {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password" validate:"required"`
	}

	if err := bindAndValidate(&req, c); err != nil {
		return err
	}

	var userID uint
	var isAdmin bool

	// Multi-user mode: username + password
	if req.Username != "" {
		user, err := s.userRepo.GetByUsername(req.Username)
		if err != nil {
			return echo.NewHTTPError(http.StatusUnauthorized, "Invalid username or password")
		}

		if !auth.CheckPasswordBcrypt(user.PasswordHash, req.Password) {
			return echo.NewHTTPError(http.StatusUnauthorized, "Invalid username or password")
		}

		userID = user.ID
		isAdmin = user.IsAdmin
	} else if s.PasswordHash != nil {
		// Backward compatibility: single password mode (no username)
		attemptedPasswordHash, err := auth.HashPassword(req.Password)
		if err != nil {
			return echo.NewHTTPError(http.StatusUnauthorized, "Invalid password")
		}

		if !attemptedPasswordHash.Equals(*s.PasswordHash) {
			return echo.NewHTTPError(http.StatusUnauthorized, "Wrong password")
		}

		// In single password mode, use a virtual user ID 0
		userID = 0
		isAdmin = true
	} else {
		return echo.NewHTTPError(http.StatusUnauthorized, "Username is required")
	}

	sess, err := session.Get(sessionKeyName, c)
	if err != nil {
		return err
	}

	// Store user info in session
	sess.Values[sessionUserIDKey] = userID
	sess.Values[sessionIsAdminKey] = isAdmin

	if !s.UseSecureCookie {
		sess.Options.Secure = false
		sess.Options.SameSite = http.SameSiteDefaultMode
	}

	if err := sess.Save(c.Request(), c.Response()); err != nil {
		return c.NoContent(http.StatusInternalServerError)
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"user_id":  userID,
		"is_admin": isAdmin,
	})
}

func (s *Session) Check(c echo.Context) error {
	sess, err := session.Get(sessionKeyName, c)
	if err != nil {
		// If the session token is invalid, advise the client browser to delete the
		// session token cookie.
		sess.Options.MaxAge = -1
		// Deliberately swallow the error because we're already returning a more
		// important error.
		sess.Save(c.Request(), c.Response())
		return err
	}

	// If IsNew is true, it means that Get created a new session on-demand rather
	// than retrieving a previously authenticated session.
	if sess.IsNew {
		return errors.New("invalid session")
	}

	// Store user info in context for later use
	if userID, ok := sess.Values[sessionUserIDKey].(uint); ok {
		c.Set("user_id", userID)
	}
	if isAdmin, ok := sess.Values[sessionIsAdminKey].(bool); ok {
		c.Set("is_admin", isAdmin)
	}

	return nil
}

func (s *Session) Delete(c echo.Context) error {
	sess, err := session.Get(sessionKeyName, c)
	if err != nil {
		return err
	}
	sess.Options.MaxAge = -1
	if err := sess.Save(c.Request(), c.Response()); err != nil {
		return c.NoContent(http.StatusInternalServerError)
	}

	return c.NoContent(http.StatusNoContent)
}

// GetCurrentUser returns the current user info for the session
func (s *Session) GetCurrentUser(c echo.Context) error {
	sess, err := session.Get(sessionKeyName, c)
	if err != nil || sess.IsNew {
		return echo.NewHTTPError(http.StatusUnauthorized, "Not logged in")
	}

	userID, _ := sess.Values[sessionUserIDKey].(uint)
	isAdmin, _ := sess.Values[sessionIsAdminKey].(bool)

	// If multi-user mode and user exists, get full user info
	if userID > 0 && s.userRepo != nil {
		user, err := s.userRepo.Get(userID)
		if err != nil {
			return echo.NewHTTPError(http.StatusUnauthorized, "User not found")
		}
		return c.JSON(http.StatusOK, map[string]interface{}{
			"user_id":     user.ID,
			"username":    user.Username,
			"is_admin":    user.IsAdmin,
			"workflow_id": user.WorkflowID,
			"nickname":    user.Nickname,
			"avatar":      user.Avatar,
		})
	}

	// Single password mode
	return c.JSON(http.StatusOK, map[string]interface{}{
		"user_id":  userID,
		"is_admin": isAdmin,
	})
}

// Helper function to get current user ID from context
func GetCurrentUserID(c echo.Context) uint {
	if userID, ok := c.Get("user_id").(uint); ok {
		return userID
	}
	return 0
}

// Helper function to check if current user is admin
func IsCurrentUserAdmin(c echo.Context) bool {
	if isAdmin, ok := c.Get("is_admin").(bool); ok {
		return isAdmin
	}
	return false
}

// Helper function to get user from model (for compatibility)
func GetUserFromContext(c echo.Context) *model.User {
	userID := GetCurrentUserID(c)
	isAdmin := IsCurrentUserAdmin(c)
	return &model.User{
		ID:      userID,
		IsAdmin: isAdmin,
	}
}

// UpdateProfile updates the current user's profile (nickname, avatar)
func (s *Session) UpdateProfile(c echo.Context) error {
	sess, err := session.Get(sessionKeyName, c)
	if err != nil || sess.IsNew {
		return echo.NewHTTPError(http.StatusUnauthorized, "Not logged in")
	}

	userID, _ := sess.Values[sessionUserIDKey].(uint)
	if userID == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "Cannot update profile in single password mode")
	}

	var req struct {
		Nickname *string `json:"nickname"`
		Avatar   *string `json:"avatar"`
	}

	if err := bindAndValidate(&req, c); err != nil {
		return err
	}

	user := &model.User{}
	if req.Nickname != nil {
		user.Nickname = req.Nickname
	}
	if req.Avatar != nil {
		user.Avatar = req.Avatar
	}

	if err := s.userRepo.Update(userID, user); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to update profile")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Profile updated successfully",
	})
}
