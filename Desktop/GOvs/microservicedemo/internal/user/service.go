package user

import (
	"context"
	"strconv"

	userv1 "github.com/yourname/microdemo/gen/user/v1"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Service struct {
	userv1.UnimplementedUserServiceServer
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func toProto(u *User) *userv1.User {
	return &userv1.User{
		Id:        u.ID.Hex(),
		Name:      u.Name,
		Email:     u.Email,
		CreatedAt: u.CreatedAt.Unix(),
	}
}

func (s *Service) Ping(ctx context.Context, _ *userv1.PingRequest) (*userv1.PingResponse, error) {
	return &userv1.PingResponse{Message: "pong"}, nil
}

func (s *Service) CreateUser(ctx context.Context, req *userv1.CreateUserRequest) (*userv1.CreateUserResponse, error) {
	u := &User{Name: req.Name, Email: req.Email}
	id, err := s.repo.Create(ctx, u)
	if err != nil {
		return nil, err
	}
	u.ID = id
	return &userv1.CreateUserResponse{User: toProto(u)}, nil
}

func (s *Service) GetUser(ctx context.Context, req *userv1.GetUserRequest) (*userv1.GetUserResponse, error) {
	oid, err := primitive.ObjectIDFromHex(req.Id)
	if err != nil {
		return nil, err
	}
	u, err := s.repo.Get(ctx, oid)
	if err != nil {
		return nil, err
	}
	return &userv1.GetUserResponse{User: toProto(u)}, nil
}

func (s *Service) ListUsers(ctx context.Context, req *userv1.ListUsersRequest) (*userv1.ListUsersResponse, error) {
	ps := req.GetPageSize()
	if ps <= 0 || ps > 100 {
		ps = 10
	}
	var skip int64
	if token := req.GetPageToken(); token != "" {
		if v, err := strconv.ParseInt(token, 10, 64); err == nil {
			skip = v
		}
	}

	users, total, err := s.repo.List(ctx, skip, int64(ps))
	if err != nil {
		return nil, err
	}
	resp := &userv1.ListUsersResponse{}
	for _, u := range users {
		resp.Users = append(resp.Users, toProto(u))
	}
	if skip+int64(ps) < total {
		resp.NextPageToken = strconv.FormatInt(skip+int64(ps), 10)
	}
	return resp, nil
}

func (s *Service) DeleteUser(ctx context.Context, req *userv1.DeleteUserRequest) (*userv1.DeleteUserResponse, error) {
	oid, err := primitive.ObjectIDFromHex(req.Id)
	if err != nil {
		return nil, err
	}
	ok, err := s.repo.Delete(ctx, oid)
	if err != nil {
		return nil, err
	}
	return &userv1.DeleteUserResponse{Deleted: ok}, nil
}
