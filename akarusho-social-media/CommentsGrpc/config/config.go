package config

import (
	"os"
	"strconv"
)

type Config struct {
	GRPCPort                  int
	HTTPPort                  int
	MongoURI                  string
	MongoDBName               string
	CommentsCollection        string
	CommentsDetailsCollection string
}

func LoadConfig() *Config {
	grpcPort := 50001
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
	commentsCollection := "comments"
	if coll := os.Getenv("COMMENTS_COLLECTION"); coll != "" {
		commentsCollection = coll
	}
	commentsDetailsCollection := "comments_details"
	if coll := os.Getenv("COMMENTS_DETAILS_COLLECTION"); coll != "" {
		commentsDetailsCollection = coll
	}

	return &Config{
		GRPCPort:                  grpcPort,
		HTTPPort:                  httpPort,
		MongoURI:                  mongoURI,
		MongoDBName:               dbName,
		CommentsCollection:        commentsCollection,
		CommentsDetailsCollection: commentsDetailsCollection,
	}
}
