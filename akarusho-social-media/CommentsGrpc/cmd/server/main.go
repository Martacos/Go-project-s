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

	"commentsgrpc/config"
	"commentsgrpc/database"

	cPay "commentsgrpc/internal/payload/impl"
	crImpl "commentsgrpc/internal/repository/impl"
	"commentsgrpc/internal/services"
	pb "commentsgrpc/proto"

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

	commentsRepo := crImpl.NewCommentsRepositoryImpl(db, cfg.CommentsCollection)
	commentsDetailsRepo := crImpl.NewCommentsDetailsRepositoryImpl(db, cfg.CommentsDetailsCollection)

	commentPayload := cPay.NewCommentPayloadImpl(commentsRepo)
	commentDetailsPayload := cPay.NewCommentDetailsPayloadImpl(commentsDetailsRepo)

	commentsService := services.NewCommentsService(
		commentsRepo,
		commentsDetailsRepo,
		commentPayload,
		commentDetailsPayload,
	)

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GRPCPort))
	if err != nil {
		log.Fatalf("Impossible d'écouter sur le port %d: %v", cfg.GRPCPort, err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterCommentsServiceServer(grpcServer, commentsService)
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
