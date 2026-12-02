# Warehouse Management Go Client

This small client uses gRPC to create a warehouse product or update its stock. It reads `config.json` from the current working directory by default, matching the payload fields used by the Python client. Pass `-config path/to/file.json` to select another file.

The client logs in to the cluster AuthService, then calls the warehousemanagement endpoint (`ds-exercise-01.netd.cs.tu-dresden.de:30051`) unless `custom-warehousemanagement-addr` is set. For a local server, set it to `localhost:50000`; loopback targets use an insecure gRPC connection, while the cluster endpoint uses TLS.

Set `action` to `create`. The product creation implementation is isolated in `create.go`.
The client attaches the bearer token and `x-caller-id-secret` metadata expected by the service.

## Your Task

Implement the missing parts in `main.go` and `create.go` to create the gRPC client and call the gRPC service and create a new product.

Please keep `username`, `password` and the product categories in `config.json` as-is. You may change the product name, description, price and initial stock. Before you send you request you must set your matriculation number in `caller-id` in `config.json`. The server will not let you modify products of other students.

## How to run

Run from this directory:

```sh
go run .
go run . -config ./config.json
```

## genproto

If you need to regenerate the generated Protocol Buffers Go code run

```sh
./genproto.sh
```
