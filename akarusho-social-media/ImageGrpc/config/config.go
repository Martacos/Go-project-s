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
	ImageCollection string
}

func LoadConfig() *Config {
	grpcPort := 10002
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
	imageCollection := "images"
	if coll := os.Getenv("IMAGES_COLLECTION"); coll != "" {
		imageCollection = coll
	}

	return &Config{
		GRPCPort:        grpcPort,
		HTTPPort:        httpPort,
		MongoURI:        mongoURI,
		MongoDBName:     dbName,
		ImageCollection: imageCollection,
	}
}
