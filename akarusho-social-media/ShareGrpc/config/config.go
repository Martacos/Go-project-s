package config

import (
	"os"
	"strconv"
)

type Config struct {
	GRPCPort                int
	HTTPPort                int
	MongoURI                string
	MongoDBName             string
	SharesCollection        string
	SharesDetailsCollection string
}

func LoadConfig() *Config {
	grpcPort := 20001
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
	sharesCollection := "shares"
	if coll := os.Getenv("SHARES_COLLECTION"); coll != "" {
		sharesCollection = coll
	}
	sharesDetailsCollection := "shares_details"
	if coll := os.Getenv("SHARES_DETAILS_COLLECTION"); coll != "" {
		sharesDetailsCollection = coll
	}

	return &Config{
		GRPCPort:                grpcPort,
		HTTPPort:                httpPort,
		MongoURI:                mongoURI,
		MongoDBName:             dbName,
		SharesCollection:        sharesCollection,
		SharesDetailsCollection: sharesDetailsCollection,
	}
}
