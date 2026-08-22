package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-077/internal/domain"
)

func ActorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		actorID := strings.TrimSpace(c.GetHeader("X-Actor-ID"))
		role := domain.Role(strings.TrimSpace(c.GetHeader("X-Actor-Role")))
		if actorID == "" || !allowedRole(role) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": gin.H{
				"code": "AUTH_REQUIRED", "message": "缺少有效的研究者身份", "fields": []any{}, "request_id": RequestID(c.Request.Context()),
			}})
			return
		}
		projectValues := strings.Split(c.GetHeader("X-Project-IDs"), ",")
		projectIDs := make([]domain.ID, 0, len(projectValues))
		for _, value := range projectValues {
			if clean := strings.TrimSpace(value); clean != "" {
				projectIDs = append(projectIDs, domain.ID(clean))
			}
		}
		actor := domain.Actor{ID: domain.ID(actorID), DisplayName: strings.TrimSpace(c.GetHeader("X-Actor-Name")), Role: role, ProjectIDs: projectIDs}
		c.Request = c.Request.WithContext(contextWith(c.Request.Context(), actorKey, actor))
		c.Next()
	}
}

func allowedRole(role domain.Role) bool {
	switch role {
	case domain.RoleResearcher, domain.RoleExpert, domain.RoleArbiter, domain.RoleCurator, domain.RoleAdmin:
		return true
	default:
		return false
	}
}
