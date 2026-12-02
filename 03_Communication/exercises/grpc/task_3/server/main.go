package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"net"
	"strings"

	inventorypb "ds.exercise.com/03_Communication/grpc-server/genproto/inventory"
	productcatalogpb "ds.exercise.com/03_Communication/grpc-server/genproto/productcatalog"
	warehousemanagementpb "ds.exercise.com/03_Communication/grpc-server/genproto/warehousemanagement"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

const clusterHost = "ds-exercise-01.netd.cs.tu-dresden.de"

type warehouseManagement struct {
	warehousemanagementpb.UnimplementedWarehouseManagementServer
	productCatalog productcatalogpb.ProductCatalogServiceClient
	inventory      inventorypb.InventoryServiceClient
}

func main() {
	clusterEntry := fmt.Sprintf("%s:%s", clusterHost, "30050")
	productCatalogConn := mustConnect(clusterEntry)
	defer productCatalogConn.Close()
	inventoryConn := mustConnect(clusterEntry)
	defer inventoryConn.Close()

	listener, err := net.Listen("tcp", ":50000")
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer()
	warehousemanagementpb.RegisterWarehouseManagementServer(server, &warehouseManagement{
		productCatalog: productcatalogpb.NewProductCatalogServiceClient(productCatalogConn),
		inventory:      inventorypb.NewInventoryServiceClient(inventoryConn),
	})
	log.Printf("warehousemanagement listening on %s", listener.Addr())
	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}

func mustConnect(address string) *grpc.ClientConn {
	var transport credentials.TransportCredentials
	if strings.Contains(address, clusterHost) {
		transport = credentials.NewTLS(&tls.Config{ServerName: clusterHost})
	} else {
		transport = insecure.NewCredentials()
	}
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(transport))
	if err != nil {
		log.Fatalf("connect to %s: %v", address, err)
	}
	return conn
}
