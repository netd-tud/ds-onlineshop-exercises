package main

import (
	"context"
	"fmt"

	whmpb "ds.exercise.com/03_Communication/grpc-client/genproto/warehousemanagement"
)

// updateStockConfig holds the input fields for changing product stock.
type updateStockConfig struct {
	ID    string `json:"id"`
	Delta int64  `json:"delta"`
}

// updateProductStock changes a product's stock and prints the resulting quantity.
func updateProductStock(ctx context.Context, client whmpb.WarehouseManagementClient, update updateStockConfig) error {
	if update.ID == "" {
		return fmt.Errorf("update stock: update_stock.id is required")
	}
	product, err := // TODO: call your Update function

	if err != nil {
		return fmt.Errorf("update product stock: %w", err)
	}
	fmt.Printf("Updated product %s; stock is now %d\n", product.GetId(), product.GetStock())
	return nil
}
