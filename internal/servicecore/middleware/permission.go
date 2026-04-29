package middleware

import (
	"net/http"
	"strings"
	"sync"

	enterprisepermission "dift_backend_auth_go/identity-service/internal/servicecore/enterprise/permission"
	"github.com/gin-gonic/gin"
)

var (
	identityPermissionOnce     sync.Once
	identityPermissionEnforcer *enterprisepermission.Enforcer
)

func Permission() gin.HandlerFunc {
	identityPermissionOnce.Do(func() {
		store := enterprisepermission.NewMemoryStore()
		for _, role := range enterprisepermission.PredefinedRoles() {
			_ = store.SaveRole(nil, role)
		}
		identityPermissionEnforcer = enterprisepermission.NewEnforcer(store, enterprisepermission.EnforcerConfig{})
	})

	return func(c *gin.Context) {
		required := c.GetHeader("X-Required-Permission")
		if strings.TrimSpace(required) == "" {
			c.Next()
			return
		}

		resource, action, ok := strings.Cut(required, ":")
		if !ok {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "invalid_required_permission"})
			return
		}

		principal := &enterprisepermission.Principal{
			ID:       coalesce(c.GetString("user_id"), c.GetHeader("X-User-ID"), "anonymous"),
			Type:     "user",
			TenantID: c.GetHeader("X-Tenant-ID"),
			Roles:    extractRoles(c.GetHeader("X-User-Roles")),
			Attributes: map[string]string{
				"path":   routeOrPath(c),
				"method": c.Request.Method,
			},
		}

		if err := identityPermissionEnforcer.Require(c.Request.Context(), enterprisepermission.CheckRequest{
			Principal: principal,
			Resource:  enterprisepermission.Resource(resource),
			Action:    enterprisepermission.Action(action),
		}); err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "permission_denied"})
			return
		}

		c.Next()
	}
}

func extractRoles(header string) []string {
	if strings.TrimSpace(header) == "" {
		return nil
	}
	parts := strings.Split(header, ",")
	roles := make([]string, 0, len(parts))
	for _, part := range parts {
		role := strings.TrimSpace(part)
		if role != "" {
			roles = append(roles, role)
		}
	}
	return roles
}
