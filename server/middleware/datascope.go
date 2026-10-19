package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/utils"
	"github.com/koomx/feking/server/utils/datascope"
)

func MustChangePwdGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}

func DataScope() gin.HandlerFunc {
	return func(c *gin.Context) {
		authorityID := utils.GetUserAuthorityId(c)
		identity := &datascope.Identity{
			UserID:      utils.GetUserID(c),
			AuthorityID: authorityID,
			Scope:       datascope.ScopeAll,
			IsSystem:    authorityID == 888,
		}
		c.Request = c.Request.WithContext(datascope.WithIdentity(c.Request.Context(), identity))
		c.Next()
	}
}
