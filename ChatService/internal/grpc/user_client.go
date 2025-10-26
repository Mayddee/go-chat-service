package grpcclient

import (
	"context"
	"google.golang.org/grpc"
	"userpb" // сгенерируем позже из user.proto
)

type UserClient struct {
	client userpb.UserServiceClient
}

func NewUserClient(conn *grpc.ClientConn) *UserClient {
	return &UserClient{
		client: userpb.NewUserServiceClient(conn),
	}
}

func (u *UserClient) ValidateToken(ctx context.Context, token string) (int64, error) {
	resp, err := u.client.ValidateToken(ctx, &userpb.ValidateTokenRequest{Token: token})
	if err != nil {
		return 0, err
	}
	if !resp.Valid {
		return 0, fmt.Errorf("unauthorized")
	}
	return resp.UserId, nil
}
