package wrapper

import (
	"context"
	goauth "github.com/diftappdev/libpackage/auth"
)

type Claims = goauth.Claims
type AuthManager = goauth.Manager
type AuthConfig = goauth.Config

func NewAuthManager(cfg AuthConfig) *AuthManager            { return goauth.NewManager(cfg) }
func ClaimsFromContext(ctx context.Context) (*Claims, bool) { return goauth.FromContext(ctx) }
