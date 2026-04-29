package servicecore

import "dift_backend_auth_go/identity-service/internal/wrapper"

func NewServiceError(code string, status int, message string) *wrapper.BaseError {
	return wrapper.NewBaseError(code, status, message)
}
