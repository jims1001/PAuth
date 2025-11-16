package main

import (
	"context"
	"log"
	"net"
	"net/http"

	userv1 "PAuth/api/user/gen/api/user/v1"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
)

type userServer struct {
	userv1.UnimplementedUserServiceServer
}

func (s *userServer) CreateUser(ctx context.Context, req *userv1.CreateUserRequest) (*userv1.CreateUserResponse, error) {
	return &userv1.CreateUserResponse{
		User: &userv1.User{
			Id:    "u123",
			Email: req.Email,
			Name:  req.Name,
		},
	}, nil
}

func (s *userServer) GetUser(ctx context.Context, req *userv1.GetUserRequest) (*userv1.GetUserResponse, error) {
	return &userv1.GetUserResponse{
		User: &userv1.User{
			Id:    req.Id,
			Email: "test@example.com",
			Name:  "Test",
		},
	}, nil
}

func main() {
	// gRPC Server
	grpcServer := grpc.NewServer()
	svc := &userServer{}
	userv1.RegisterUserServiceServer(grpcServer, svc)

	lis, _ := net.Listen("tcp", ":9090")
	go grpcServer.Serve(lis)

	// HTTP Gateway
	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithInsecure()}
	_ = userv1.RegisterUserServiceHandlerFromEndpoint(context.Background(), mux, "localhost:9090", opts)

	log.Println("HTTP Gateway running: 8080")
	http.ListenAndServe(":8080", mux)
}
