package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	authpb "ds.exercise.com/03_Communication/grpc-client/genproto/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

// config holds the client settings and action-specific input.
type config struct {
	Username         string              `json:"username"`
	Password         string              `json:"password"`
	CallerID         string              `json:"caller-id"`
	WarehouseAddress string              `json:"custom-warehousemanagement-addr"`
	Action           string              `json:"action"`
	CreateProduct    createProductConfig `json:"create_product"`
	UpdateStock      updateStockConfig   `json:"update_stock"`
}

// loadConfig reads and validates the client configuration at path.
func loadConfig(path string) (config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return config{}, fmt.Errorf("read config %q: %w", path, err)
	}
	var cfg config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return config{}, fmt.Errorf("parse config %q: %w", path, err)
	}
	if cfg.Username == "" || cfg.Password == "" {
		return config{}, errors.New("config must include username and password")
	}
	if cfg.CallerID == "" {
		return config{}, errors.New("config must include caller-id")
	}
	return cfg, nil
}

// authenticate logs in and returns the service token.
func authenticate(ctx context.Context, username, password string) (string, error) {
	conn, err := grpc.NewClient(authAddress, channelOptions(authAddress)...)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	response, err := authpb.NewAuthServiceClient(conn).Login(ctx, &authpb.LoginRequest{Username: username, Password: password})
	if err != nil {
		return "", err
	}
	if response.GetToken() == "" {
		return "", errors.New("auth service returned an empty token")
	}
	return response.GetToken(), nil
}

// channelOptions returns transport credentials appropriate for address.
func channelOptions(address string) []grpc.DialOption {
	if strings.HasPrefix(address, "localhost:") || strings.HasPrefix(address, "127.0.0.1:") {
		return []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	}
	return []grpc.DialOption{grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{ServerName: clusterHost}))}
}

// fatal prints err to standard error and exits the process.
func fatal(err error) { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
