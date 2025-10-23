package config

import (
	"os"
	"strconv"
)

type Config struct {
	GRPCPort               int
	HTTPPort               int
	MongoURI               string
	MongoDBName            string
	LikesCollection        string
	LikesDetailsCollection string
}

func LoadConfig() *Config {
	grpcPort := 10001
	if port := os.Getenv("GRPC_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			grpcPort = p
		}
	}
	httpPort := 8080
	if port := os.Getenv("HTTP_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			httpPort = p
		}
	}
	mongoURI := "mongodb://localhost:27017"
	if uri := os.Getenv("MONGO_URI"); uri != "" {
		mongoURI = uri
	}
	dbName := "nouveaute_content"
	if name := os.Getenv("MONGO_DB"); name != "" {
		dbName = name
	}
	likesCollection := "likes"
	if coll := os.Getenv("LIKES_COLLECTION"); coll != "" {
		likesCollection = coll
	}
	likesDetailsCollection := "likes_details"
	if coll := os.Getenv("LIKES_DETAILS_COLLECTION"); coll != "" {
		likesDetailsCollection = coll
	}

	return &Config{
		GRPCPort:               grpcPort,
		HTTPPort:               httpPort,
		MongoURI:               mongoURI,
		MongoDBName:            dbName,
		LikesCollection:        likesCollection,
		LikesDetailsCollection: likesDetailsCollection,
	}
}
