package middleware

import (
	"github.com/azmiagr/lms-project/internal/repository"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/database/mariadb"
	"github.com/azmiagr/lms-project/pkg/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func (m *middleware) AuthenticateUser(c *gin.Context) {
	bearer := c.GetHeader("Authorization")
	if bearer == "" {
		response.Error(c, http.StatusUnauthorized, "empty token", nil)
		c.Abort()
		return
	}

	parts := strings.Split(bearer, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		response.Error(c, http.StatusUnauthorized, "invalid authorization header format", nil)
		c.Abort()
		return
	}
	token := parts[1]

	userID, _, err := m.jwtAuth.ValidateToken(token)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "failed to validate token", err)
		c.Abort()
		return
	}

	user, err := m.service.User.GetUser(model.UserParam{
		UserID: userID,
	})
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "please login first", nil)
		c.Abort()
		return
	}

	if user.Status != "active" {
		response.Error(c, http.StatusUnauthorized, "your account has been deactivated. Please contact administrator", nil)
		c.Abort()
		return
	}

	c.Set("user", user)
	c.Next()
}

func (m *middleware) OptionalAuthenticateUser(c *gin.Context) {
	bearer := c.GetHeader("Authorization")
	if bearer == "" {
		c.Next()
		return
	}

	parts := strings.Split(bearer, " ")
	if len(parts) != 2 {
		c.Next()
		return
	}

	token := parts[1]
	userID, _, err := m.jwtAuth.ValidateToken(token)
	if err != nil {
		c.Next()
		return
	}

	user, err := m.service.User.GetUser(model.UserParam{
		UserID: userID,
	})
	if err != nil {
		c.Next()
		return
	}

	if user.Status != "active" {
		c.Next()
		return
	}

	c.Set("user", user)
	c.Next()
}

func (m *middleware) AuthenticateELearningUser(c *gin.Context) {
	bearer := c.GetHeader("Authorization")
	if bearer == "" {
		response.Error(c, http.StatusUnauthorized, "empty token", nil)
		c.Abort()
		return
	}

	parts := strings.Split(bearer, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		response.Error(c, http.StatusUnauthorized, "invalid authorization header format", nil)
		c.Abort()
		return
	}
	token := parts[1]

	userID, _, err := m.jwtAuth.ValidateToken(token)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "failed to validate token", err)
		c.Abort()
		return
	}

	tokenHash := repository.HashToken(token)
	session, err := m.repo.UserSession.GetUserSessionByTokenHash(mariadb.Connection, tokenHash)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			response.Error(c, http.StatusUnauthorized, "session expired or invalid", nil)
			c.Abort()
			return
		}
		response.Error(c, http.StatusInternalServerError, "failed to validate session", err)
		c.Abort()
		return
	}

	go func() {
		db := mariadb.Connection
		tx := db.Begin()
		_ = m.repo.UserSession.UpdateLastActivity(tx, session.SessionID)
		_ = tx.Commit()
	}()

	elearningUser, err := m.service.ELearningUser.GetELearningUser(model.UserParam{
		ElearningUserID: userID,
	})
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "please login first", nil)
		c.Abort()
		return
	}

	if elearningUser.Status != "active" {
		response.Error(c, http.StatusUnauthorized, "your account has been deactivated. Please contact administrator", nil)
		c.Abort()
		return
	}

	c.Set("elearning_user", elearningUser)
	c.Next()
}

func (m *middleware) OptionalAuthenticateELearningUser(c *gin.Context) {
	bearer := c.GetHeader("Authorization")

	if bearer == "" {
		c.Next()
		return
	}

	parts := strings.Split(bearer, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		c.Next()
		return
	}

	userID, userType, err := m.jwtAuth.ValidateToken(parts[1])
	if err != nil {
		c.Next()
		return
	}

	if userType != "elearning" {
		c.Next()
		return
	}

	user, err := m.service.ELearningUser.GetELearningUser(model.UserParam{
		ElearningUserID: userID,
	})
	if err != nil {
		c.Next()
		return
	}

	c.Set("elearning_user", user)
	c.Next()
}
