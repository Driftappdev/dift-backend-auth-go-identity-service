package grpc

import (
	"context"
	"strings"

	repoport "dift_backend_auth_go/identity-service/internal/interface/repository"
	"dift_backend_auth_go/identity-service/internal/wrapper"
	identitypb "dift_backend_auth_go/identity-service/proto/pb/identity"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type IdentityGRPCServer struct {
	identitypb.UnimplementedIdentityServiceServer
	repo repoport.IdentityRepository
}

func NewIdentityGRPCServer(repo repoport.IdentityRepository) *IdentityGRPCServer {
	return &IdentityGRPCServer{repo: repo}
}

func (s *IdentityGRPCServer) GetUserByEmail(ctx context.Context, req *identitypb.GetUserByEmailRequest) (*identitypb.UserResponse, error) {
	email := wrapper.CleanEmail(req.GetEmail())
	if err := wrapper.ValidateEmail(email); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	u, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to query user")
	}
	if u == nil {
		return &identitypb.UserResponse{}, nil
	}
	return &identitypb.UserResponse{Id: u.ID, Name: u.Name, Email: u.Email, Phone: u.Phone, Password: u.Password}, nil
}

func (s *IdentityGRPCServer) CreateEmailUser(ctx context.Context, req *identitypb.CreateEmailUserRequest) (*identitypb.UserResponse, error) {
	name := wrapper.CleanString(req.GetName())
	email := wrapper.CleanEmail(req.GetEmail())
	password := strings.TrimSpace(req.GetPassword())

	if err := wrapper.Required("name", name); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := wrapper.MaxLen("name", name, 100); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := wrapper.ValidateEmail(email); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if password == "" {
		return nil, status.Error(codes.InvalidArgument, "password is required")
	}

	u, err := s.repo.CreateEmailUser(ctx, name, email, password)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") || strings.Contains(strings.ToLower(err.Error()), "exists") {
			return nil, status.Error(codes.AlreadyExists, "email already exists")
		}
		return nil, status.Error(codes.Internal, "failed to create user")
	}
	return &identitypb.UserResponse{Id: u.ID, Name: u.Name, Email: u.Email, Phone: u.Phone, Password: u.Password}, nil
}

func (s *IdentityGRPCServer) GetUserRoles(ctx context.Context, req *identitypb.GetUserRolesRequest) (*identitypb.GetUserRolesResponse, error) {
	userID := wrapper.CleanString(req.GetUserId())
	if err := wrapper.Required("user_id", userID); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	roles, err := s.repo.GetUserRoles(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to get user roles")
	}
	out := make([]*identitypb.Role, 0, len(roles))
	for _, r := range roles {
		out = append(out, &identitypb.Role{Name: r})
	}
	return &identitypb.GetUserRolesResponse{Roles: out}, nil
}

func (s *IdentityGRPCServer) Health(ctx context.Context, req *identitypb.HealthRequest) (*identitypb.HealthResponse, error) {
	_ = req
	if err := s.repo.Ping(ctx); err != nil {
		return nil, status.Error(codes.Unavailable, "database unavailable")
	}
	return &identitypb.HealthResponse{Status: "ok"}, nil
}
