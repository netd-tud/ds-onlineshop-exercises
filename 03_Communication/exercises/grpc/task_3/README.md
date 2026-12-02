# Warehouse Management Go Server

Until now you just interacted with a gRPC Server running on a remote machine.
In the last task you extended a `.proto` file with you own RPC to alter the
stock level of products.

## Your Task

1. Extend the given gRPC Server code with your implementation of the `UpdateProductStock`
RPC you defined in the last task.

2. Extend your gRPC Client from the first task with a implementation for your own
`UpdateProductStock` RPC. Depending on your naming in task_2 you might need
to modify the given`config.json` or other lines inside the newly given client code.

3. Run the server locally and connect with your client and alter the stock of
a product that you created beforehand.

## genproto

Since you modified the `.proto` file you will need to regenerate the generated
Protocol Buffers Go code. Before you run the following script verify you placed
your `warehousemanagement.proto` inside the `protos/warehousemanagement/` directory.

```sh
.server/genproto.sh
```
