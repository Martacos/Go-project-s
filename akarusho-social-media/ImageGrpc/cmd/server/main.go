package main

import (
	"context"
	"fmt"
	"imagegrpc/config"
	"imagegrpc/database"
	"imagegrpc/internal/repository/impl"
	"imagegrpc/internal/services"
	pb "imagegrpc/proto"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	cfg := config.LoadConfig()

	client, err := database.Connect(cfg.MongoURI)
	if err != nil {
		log.Fatalf("Erreur de connexion à MongoDB: %v", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := client.Disconnect(ctx); err != nil {
			log.Fatalf("Erreur lors de la déconnexion du client MongoDB: %v", err)
		}
	}()

	db := client.Database(cfg.MongoDBName)

	imageRepo := impl.NewImageRepositoryImpl(db, cfg.ImageCollection)
	fileUploadService := services.NewImageService(imageRepo)

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GRPCPort))
	if err != nil {
		log.Fatalf("Impossible d'écouter sur le port %d: %v", cfg.GRPCPort, err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterFileUploadServiceServer(grpcServer, fileUploadService)
	reflection.Register(grpcServer)

	go services.WatchBuffer(10, 30, 5)

	go func() {
		log.Printf("Serveur gRPC démarré sur le port %d", cfg.GRPCPort)
		if err := grpcServer.Serve(listener); err != nil {
			log.Fatalf("Erreur lors de l'exécution du serveur gRPC: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("Arrêt du serveur gRPC...")
	grpcServer.GracefulStop()
	log.Println("Serveur gRPC arrêté.")
}
