package http

import (
	"net/http"
	"time"

	"dift_backend_auth_go/identity-service/internal/interface/repository"
	"dift_backend_auth_go/identity-service/internal/wrapper"
	"github.com/gin-gonic/gin"
)

func Health(repo repository.IdentityRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		if err := repo.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "down"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "identity-service"})
	}
}

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := c.GetHeader("X-Request-ID")
		if rid == "" {
			rid = time.Now().UTC().Format("20060102150405.000000000")
		}
		c.Set("request_id", rid)
		c.Header("X-Request-ID", rid)
		c.Next()
	}
}

func Recovery() gin.HandlerFunc {
	logger := wrapper.NewJSONLogger(wrapper.LevelError)
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		logger.Error("panic_recovered", wrapper.LogField("error", recovered))
		be := wrapper.NewBaseError("INTERNAL_ERROR", http.StatusInternalServerError, "internal server error")
		c.AbortWithStatusJSON(wrapper.HTTPStatus(be), wrapper.APIResponse(be))
	})
}
