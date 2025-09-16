package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/yourname/microdemo/internal/config"
	"github.com/yourname/microdemo/internal/db"
	"github.com/yourname/microdemo/internal/server"
	"github.com/yourname/microdemo/internal/user"
)

func main() {
	cfg := config.Load()

	ctx := context.Background()
	client, coll := db.MustMongo(ctx, cfg)
	repo := user.NewMongoRepo(client, coll)
	if err := repo.Init(ctx); err != nil {
		log.Fatal(err)
	}
	svc := user.NewService(repo)

	gs, err := server.NewGRPCServer(":"+cfg.GRPCPort, svc)
	if err != nil {
		log.Fatal(err)
	}

	errCh := make(chan error, 1)
	go func() { errCh <- gs.Start() }()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-sigCh:
		log.Println("signal received, shutting down...")
	case e := <-errCh:
		log.Printf("server error: %v", e)
	}

	gs.Stop()
	ctx2, cancel := context.WithTimeout(context.Background(), cfg.ShutdownGrace)
	defer cancel()
	_ = client.Disconnect(ctx2)
}
