package main

import (
	"go-micro/config"
	"go-micro/handler"
	"go-micro/proto"
	"go-micro/repository"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"log"
	"net"
)

func main() {
	config.ConnectDatabase()

	repo, err := repository.NewCustomerRepository()
	if err != nil {
		log.Fatalf("failed to initialize repository: %v", err)
	}

	srv := grpc.NewServer()
	proto.RegisterCustomerServiceServer(srv, &handler.CustomerHandler{
		Repo: repo,
	})

	reflection.Register(srv)

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	log.Println("Server is running on port :50051")

	if err := srv.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
