package main

import (
	"Clavis/src/config"
	"Clavis/src/networking"
	"Clavis/src/persistence"
	"context"
	"errors"
	"log"
	"os"
)

func main() {

	config, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("error trying to load config: %v", err)
	}
	handler := networking.NewHandler(config.MaxBytes, config.SnapshotPath, config.SnapshotInterval, config.ReadTimeout)

	snapshot, err := persistence.Load(config.SnapshotPath)
	switch {
	case err == nil:
		err = handler.Dispatch.Store.Restore(snapshot)
		if err != nil {
			log.Fatalf("error trying to restore snapshot: %v", err)
		}
	case errors.Is(err, os.ErrNotExist):
		log.Printf("no snapshots found during startup")
	default:
		log.Fatal("loading snapshot: ", err)
	}

	if config.ExpireInterval > 0 {
		handler.Dispatch.Store.StartActiveExpireCycle(context.Background(), config.ExpireInterval)
	}
	if config.SnapshotInterval > 0 {
		handler.Dispatch.StartSnapshotCycle(context.Background())
	}

	err = handler.Server(config.Addr)
	if err != nil {
		log.Fatal(err)
	}

}
