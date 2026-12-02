package main

import (
	"context"
	"fmt"

	commonpb "ds.exercise.com/03_Communication/grpc-client/genproto/common"
	whmpb "ds.exercise.com/03_Communication/grpc-client/genproto/warehousemanagement"
)

// createProductConfig holds the input fields for creating a product.
type createProductConfig struct {
	Name        string `json:"name"`
	// TODO: extend the struct with the attributes expected by the server
}

// createProduct creates a product and prints its name and ID.
func createProduct(ctx context.Context, client whmpb.WarehouseManagementClient, product createProductConfig) error {
	response, err := // TODO: Call RPC to create a new Product

	if err != nil {
		return fmt.Errorf("create product: %w", err)
	}
	if response == nil {
		return fmt.Errorf("create product: server returned no response")
	}

	p := // TODO: extract product from response
	fmt.Printf("Created product %s (%s)\n", p.GetName(), p.GetId())

	return nil
}
