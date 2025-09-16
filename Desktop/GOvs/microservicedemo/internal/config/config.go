package config

import (
	"log"
	"os"
	"time"
)

type Config struct {
	MongoURI      string
	MongoDB       string
	UserColl      string
	GRPCPort      string
	ShutdownGrace time.Duration
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func Load() *Config {
	c := &Config{
		MongoURI:      getenv("MONGO_URI", "mongodb://mongo:27017"),
		MongoDB:       getenv("MONGO_DB", "usersdb"),
		UserColl:      getenv("MONGO_USER_COLL", "users"),
		GRPCPort:      getenv("GRPC_PORT", "50051"),
		ShutdownGrace: 10 * time.Second,
	}
	log.Printf("[config] mongo=%s db=%s coll=%s grpc=:%s",
		c.MongoURI, c.MongoDB, c.UserColl, c.GRPCPort)
	return c
}
