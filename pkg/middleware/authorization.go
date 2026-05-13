package middleware

import (
	"github.com/azmiagr/lms-project/pkg/constant"
	"github.com/azmiagr/lms-project/pkg/response"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (m *middleware) checkRole(c *gin.Context, allowedRoles []uuid.UUID) bool {
	user, err := m.jwtAuth.GetLoginUser(c)
	if err != nil {
		response.Error(c, http.StatusForbidden, "access denied", err)
		c.Abort()
		return false
	}

	if slices.Contains(allowedRoles, user.RoleID) {
		return true
	}

	response.Error(c, http.StatusForbidden, "access denied", nil)
	c.Abort()
	return false
}

func (m *middleware) checkRoleELearning(c *gin.Context, allowedRoles []string) bool {
	bearer := c.GetHeader("Authorization")
	if bearer == "" {
		response.Error(c, http.StatusUnauthorized, "empty token", nil)
		c.Abort()
		return false
	}

	parts := strings.Split(bearer, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		response.Error(c, http.StatusUnauthorized, "invalid authorization header format", nil)
		c.Abort()
		return false
	}
	token := parts[1]

	_, userType, roleName, err := m.jwtAuth.ValidateTokenWithRole(token)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "failed to validate token", err)
		c.Abort()
		return false
	}

	if userType != "elearning" {
		response.Error(c, http.StatusForbidden, "access denied", nil)
		c.Abort()
		return false
	}

	if slices.Contains(allowedRoles, roleName) {
		return true
	}

	response.Error(c, http.StatusForbidden, "access denied", nil)
	c.Abort()
	return false
}

func (m *middleware) OnlyAdmin(c *gin.Context) {
	if !m.checkRole(c, []uuid.UUID{constant.RoleAdmin}) {
		return
	}

	c.Next()
}

func (m *middleware) OnlyTeacher(c *gin.Context) {
	if !m.checkRoleELearning(c, []string{"teacher"}) {
		return
	}

	c.Next()
}
