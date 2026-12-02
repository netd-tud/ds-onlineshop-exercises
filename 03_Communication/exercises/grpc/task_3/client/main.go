package main

import (
	"context"
	"flag"
	"fmt"
	"strings"
	"time"

	whmpb "ds.exercise.com/03_Communication/grpc-client/genproto/warehousemanagement"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	clusterHost      = "ds-exercise-01.netd.cs.tu-dresden.de"
	authAddress      = clusterHost + ":30060"
	warehouseAddress = clusterHost + ":30051"
)

// main loads configuration and runs the requested warehouse action.
func main() {
	configPath := flag.String("config", "config.json", "path to the JSON configuration file")
	flag.Parse()

	// load config file
	cfg, err := loadConfig(*configPath)
	if err != nil {
		fatal(err)
	}

	// authenticate and get a service token
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	token, err := authenticate(ctx, cfg.Username, cfg.Password)
	if err != nil {
		fatal(fmt.Errorf("authenticate: %w", err))
	}

	// set connection address
	address := cfg.WarehouseAddress
	if address == "" {
		address = warehouseAddress
	}

	// create new client object
	conn, err := grpc.NewClient(address, channelOptions(address)...)
	if err != nil {
		fatal(fmt.Errorf("connect to warehousemanagement: %w", err))
	}
	defer conn.Close()
	client := // TODO: Use connection to create a new WarehouseManagement Client

	// append service token and caller id to context
	callCtx, callCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer callCancel()
	callCtx = metadata.AppendToOutgoingContext(callCtx,
		"authorization", "Bearer "+token,
		"x-caller-id-secret", cfg.CallerID,
	)

	// call desired function
	switch strings.ToLower(strings.TrimSpace(cfg.Action)) {
	case "create":
		if err := createProduct(callCtx, client, cfg.CreateProduct); err != nil {
			fatal(err)
		}
	case "update":
		if err := updateProductStock(callCtx, client, cfg.UpdateStock); err != nil {
			fatal(err)
		}
	default:
		fatal(fmt.Errorf("invalid action %q: use create or update", cfg.Action))
	}
}
