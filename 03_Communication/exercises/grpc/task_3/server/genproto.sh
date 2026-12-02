#!/bin/bash -eu

PATH=$PATH:$(go env GOPATH)/bin
protodir=../protos
outdir=./genproto

rm -rf $outdir
mkdir -p $outdir

protoc --proto_path=$protodir \
  --go_out=./$outdir --go_opt=paths=source_relative \
  --go-grpc_out=./$outdir --go-grpc_opt=paths=source_relative \
  --go-grpc_opt=Mcommon/common.proto=ds.exercise.com/03_Communication/grpc-server/genproto/common \
  --go_opt=Mcommon/common.proto=ds.exercise.com/03_Communication/grpc-server/genproto/common \
  --go-grpc_opt=Mproductcatalog/productcatalog.proto=ds.exercise.com/03_Communication/grpc-server/genproto/productcatalog \
  --go_opt=Mproductcatalog/productcatalog.proto=ds.exercise.com/03_Communication/grpc-server/genproto/productcatalog \
  --go-grpc_opt=Minventory/inventory.proto=ds.exercise.com/03_Communication/grpc-server/genproto/inventory \
  --go_opt=Minventory/inventory.proto=ds.exercise.com/03_Communication/grpc-server/genproto/inventory \
  $protodir/warehousemanagement/warehousemanagement.proto \
  $protodir/common/common.proto \
  $protodir/inventory/inventory.proto \
  $protodir/productcatalog/productcatalog.proto
