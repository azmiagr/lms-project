package middleware

import (
	"net/http"
	"stuudi/pkg/constant"
	"stuudi/pkg/response"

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

	for _, roleID := range allowedRoles {
		if user.RoleID == roleID {
			return true
		}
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
	if !m.checkRole(c, []uuid.UUID{constant.RoleTeacher}) {
		return
	}

	c.Next()
}
