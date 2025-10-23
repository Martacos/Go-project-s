package config

import (
	"os"
	"strconv"
)

type Config struct {
	GRPCPort        int
	HTTPPort        int
	MongoURI        string
	MongoDBName     string
	MongoCollection string
}

func LoadConfig() *Config {
	grpcPort := 60001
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
	collection := "content"
	if coll := os.Getenv("MONGO_COLLECTION"); coll != "" {
		collection = coll
	}

	return &Config{
		GRPCPort:        grpcPort,
		HTTPPort:        httpPort,
		MongoURI:        mongoURI,
		MongoDBName:     dbName,
		MongoCollection: collection,
	}
}
