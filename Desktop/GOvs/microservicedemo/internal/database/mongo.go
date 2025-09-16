package db

import (
	"context"
	"log"

	"github.com/yourname/microdemo/internal/config"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func MustMongo(ctx context.Context, cfg *config.Config) (*mongo.Client, *mongo.Collection) {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		log.Fatalf("mongo connect: %v", err)
	}
	coll := client.Database(cfg.MongoDB).Collection(cfg.UserColl)
	return client, coll
}
