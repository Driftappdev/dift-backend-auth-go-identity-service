package middleware

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"time"

	enterpriseidempotency "dift_backend_auth_go/identity-service/internal/servicecore/enterprise/idempotency"
	"github.com/gin-gonic/gin"
)

type cachedHTTPResponse struct {
	Status      int    `json:"status"`
	ContentType string `json:"content_type"`
	Body        string `json:"body"`
}

var identityEnterpriseIdempotency = enterpriseidempotency.NewManager(
	enterpriseidempotency.NewMemoryStore(),
	enterpriseidempotency.Config{
		DefaultTTL:         10 * time.Minute,
		DefaultNamespace:   "http",
		ServiceName:        "identity-service",
		StrictPayloadCheck: true,
		MaxRetryAttempts:   1,
		LockTTL:            30 * time.Second,
	},
)

func Idempotency() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !isMutatingMethod(c.Request.Method) {
			c.Next()
			return
		}

		key := c.GetHeader("Idempotency-Key")
		if key == "" {
			c.Next()
			return
		}

		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid_request_body"})
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(bodyBytes))

		route := routeOrPath(c)
		namespace := "http"
		result, err := identityEnterpriseIdempotency.Evaluate(c.Request.Context(), &enterpriseidempotency.Request{
			Key:           key,
			Namespace:     namespace,
			Payload:       map[string]any{"method": c.Request.Method, "route": route, "body": string(bodyBytes)},
			UserID:        c.GetString("user_id"),
			ServiceName:   "identity-service",
			OperationName: route,
			Metadata:      map[string]string{"method": c.Request.Method, "route": route},
			TTL:           10 * time.Minute,
		})
		if err != nil {
			switch {
			case errors.Is(err, enterpriseidempotency.ErrKeyConflict):
				c.AbortWithStatusJSON(http.StatusConflict, gin.H{"error": "idempotency_conflict"})
			case errors.Is(err, enterpriseidempotency.ErrRequestInFlight):
				c.AbortWithStatusJSON(http.StatusConflict, gin.H{"error": "idempotency_in_flight"})
			default:
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "idempotency_failed"})
			}
			return
		}

		if result.IsCached {
			var cached cachedHTTPResponse
			if _, ok, cacheErr := identityEnterpriseIdempotency.GetCachedResponse(c.Request.Context(), namespace, key, &cached); cacheErr == nil && ok {
				contentType := cached.ContentType
				if contentType == "" {
					contentType = "application/json"
				}
				c.Data(cached.Status, contentType, []byte(cached.Body))
				c.Abort()
				return
			}
			c.Status(result.Record.HTTPStatus)
			c.Abort()
			return
		}

		bw := &bodyWriter{ResponseWriter: c.Writer}
		c.Writer = bw
		c.Next()

		if c.Writer.Status() >= http.StatusInternalServerError {
			_ = identityEnterpriseIdempotency.Fail(c.Request.Context(), namespace, key, http.StatusText(c.Writer.Status()))
			return
		}

		_ = identityEnterpriseIdempotency.Complete(c.Request.Context(), namespace, key, cachedHTTPResponse{
			Status:      c.Writer.Status(),
			ContentType: c.Writer.Header().Get("Content-Type"),
			Body:        string(bw.body),
		}, c.Writer.Status())
	}
}

type bodyWriter struct {
	gin.ResponseWriter
	body []byte
}

func (w *bodyWriter) Write(b []byte) (int, error) {
	w.body = append(w.body, b...)
	return w.ResponseWriter.Write(b)
}

func (w *bodyWriter) WriteString(s string) (int, error) {
	w.body = append(w.body, s...)
	return w.ResponseWriter.WriteString(s)
}

func isMutatingMethod(method string) bool {
	return method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch || method == http.MethodDelete
}
