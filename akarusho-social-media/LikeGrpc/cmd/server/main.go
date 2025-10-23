package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"likegrpc/config"
	"likegrpc/database"
	likePay "likegrpc/internal/payload/impl"
	likeImpl "likegrpc/internal/repository/impl"
	likeService "likegrpc/internal/service"
	pb "likegrpc/proto"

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
			log.Fatalf("Erreur lors de la déconnexion de MongoDB: %v", err)
		}
	}()
	db := client.Database(cfg.MongoDBName)

	likeRepo := likeImpl.NewLikeRepositoryImpl(db, cfg.LikesCollection)
	likeDetailsRepo := likeImpl.NewLikeDetailsRepositoryImpl(db, cfg.LikesDetailsCollection)

	likePayload := likePay.NewLikePayloadImpl(likeRepo)
	likeDetailsPayload := likePay.NewLikeDetailsPayloadImpl(likeDetailsRepo)

	service := likeService.NewLikeService(likeRepo, likeDetailsRepo, likePayload, likeDetailsPayload)

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GRPCPort))
	if err != nil {
		log.Fatalf("Erreur lors de l'écoute sur le port %d: %v", cfg.GRPCPort, err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterLikeServiceServer(grpcServer, service)
	reflection.Register(grpcServer)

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
