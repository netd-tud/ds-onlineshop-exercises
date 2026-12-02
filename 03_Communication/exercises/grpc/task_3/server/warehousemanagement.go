package main

import (
	"context"
	"fmt"

	commonpb "ds.exercise.com/03_Communication/grpc-server/genproto/common"
	inventorypb "ds.exercise.com/03_Communication/grpc-server/genproto/inventory"
	productcatalogpb "ds.exercise.com/03_Communication/grpc-server/genproto/productcatalog"
	warehousemanagementpb "ds.exercise.com/03_Communication/grpc-server/genproto/warehousemanagement"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func (wm *warehouseManagement) CreateNewProduct(ctx context.Context, req *warehousemanagementpb.CreateWarehouseProductRequest) (*warehousemanagementpb.CreateWarehouseProductResponse, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok || len(md.Get("authorization")) == 0 {
		return nil, status.Error(codes.Unauthenticated, "authorization header is missing")
	}
	if len(md.Get("x-caller-id-secret")) == 0 {
		return nil, status.Error(codes.Unauthenticated, "caller ID is missing")
	}
	ctx = metadata.NewOutgoingContext(ctx, md.Copy())

	catalogResponse, err := wm.productCatalog.CreateNewProduct(ctx, &productcatalogpb.CreateNewProductRequest{
		Name:        req.GetName(),
		Description: req.GetDescription(),
		PriceUsd: &commonpb.Money{
			CurrencyCode: req.GetPriceUsd().GetCurrencyCode(),
			Units:        req.GetPriceUsd().GetUnits(),
			Nanos:        req.GetPriceUsd().GetNanos(),
		},
		Categories: req.GetCategories(),
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "create product in catalog: %v", err)
	}
	productID := catalogResponse.GetProduct().GetId()

	_, err = wm.inventory.CreateNewInventoryProduct(ctx, &inventorypb.CreateNewInventoryProductRequest{
		Id:           productID,
		InitialStock: req.GetInitialStock(),
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "create initial inventory for product %s: %v", productID, err)
	}

	product := catalogResponse.GetProduct()
	fmt.Printf("Created Product: {%v}", product)

	return &warehousemanagementpb.CreateWarehouseProductResponse{Product: &warehousemanagementpb.WarehouseProduct{
		Id:          product.GetId(),
		Name:        product.GetName(),
		Description: product.GetDescription(),
		PriceUsd: &commonpb.Money{
			CurrencyCode: product.GetPriceUsd().GetCurrencyCode(),
			Units:        product.GetPriceUsd().GetUnits(),
			Nanos:        product.GetPriceUsd().GetNanos(),
		},
		Categories: product.GetCategories(),
	}}, nil
}

func (wm *warehouseManagement) UpdateProductStock(ctx context.Context, req *warehousemanagementpb.ChangeWarehouseProductStockRequest) (*warehousemanagementpb.ChangeWarehouseProductStockResponse, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok || len(md.Get("authorization")) == 0 {
		return nil, status.Error(codes.Unauthenticated, "authorization header is missing")
	}
	if len(md.Get("x-caller-id-secret")) == 0 {
		return nil, status.Error(codes.Unauthenticated, "caller ID is missing")
	}
	ctx = metadata.NewOutgoingContext(ctx, md.Copy())

	response, err := // TODO: Update stock of product in inventoryservice

	if err != nil {
		return nil, status.Errorf(codes.Internal, "update inventory stock: %v", err)
	}
	if response.GetProduct() == nil {
		return nil, status.Error(codes.Internal, "inventory service returned no product")
	}
	return &warehousemanagementpb.ChangeWarehouseProductStockResponse{
		Id:    response.GetProduct().GetId(),
		Stock: response.GetProduct().GetStock(),
	}, nil
}
