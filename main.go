package main

import (
	"context"
	"log"
	"net"
	"net/http"

	userv1 "PAuth/api/user/gen/api/user/v1" // 按你的实际路径改

	"github.com/gin-gonic/gin"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type userServer struct {
	userv1.UnimplementedUserServiceServer
	// 实现你的方法
}

func main() {
	// ========= 1. 启动 gRPC Server =========
	grpcServer := grpc.NewServer()
	svc := &userServer{}
	userv1.RegisterUserServiceServer(grpcServer, svc)

	// 注意：端口别冲突，改成你确认空闲的
	grpcAddr := ":9090"

	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", grpcAddr, err)
	}

	go func() {
		log.Println("gRPC server listening on", grpcAddr)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("failed to serve gRPC: %v", err)
		}
	}()

	// ========= 2. 创建 grpc-gateway mux =========
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	gwMux := runtime.NewServeMux()
	dialOpts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()), // 替代 WithInsecure
	}

	if err := userv1.RegisterUserServiceHandlerFromEndpoint(
		ctx,
		gwMux,
		"localhost"+grpcAddr, // "localhost:9090"
		dialOpts,
	); err != nil {
		log.Fatalf("failed to register http gateway: %v", err)
	}

	// ========= 3. 用 Gin 包一层 HTTP =========
	router := gin.Default()

	// 可以加一点自己的路由
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// 把 grpc-gateway 的 mux 挂到 Gin 上
	// 所有 /api/* 的请求都会交给 grpc-gateway 处理
	router.Any("/api/*any", gin.WrapH(gwMux))

	httpAddr := ":8080" // 同样注意不要跟其他服务冲突

	log.Println("HTTP (Gin + grpc-gateway) listening on", httpAddr)
	if err := router.Run(httpAddr); err != nil {
		log.Fatalf("failed to run gin server: %v", err)
	}
}
