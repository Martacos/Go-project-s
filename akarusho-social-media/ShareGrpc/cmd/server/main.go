package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"sharegrpc/config"
	"sharegrpc/database"
	pay "sharegrpc/internal/payload/impl" // Payloads
	"sharegrpc/internal/repository/impl"  // Repositories
	services "sharegrpc/internal/service"
	pb "sharegrpc/proto"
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

	sharesRepo := impl.NewSharesRepositoryImpl(db, cfg.SharesCollection)
	shareDetailsRepo := impl.NewShareDetailsRepositoryImpl(db, cfg.SharesDetailsCollection)

	sharePayload := pay.NewSharePayloadImpl(sharesRepo)
	shareDetailsPayload := pay.NewShareDetailsPayloadImpl(shareDetailsRepo)

	shareService := services.NewSharesService(sharesRepo, shareDetailsRepo, sharePayload, shareDetailsPayload)

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GRPCPort))
	if err != nil {
		log.Fatalf("Erreur lors de l'écoute sur le port %d: %v", cfg.GRPCPort, err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterSharesServiceServer(grpcServer, shareService)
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
