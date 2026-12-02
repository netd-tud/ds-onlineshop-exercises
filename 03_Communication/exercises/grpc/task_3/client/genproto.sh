#!/bin/bash -eu

PATH=$PATH:$(go env GOPATH)/bin
protodir=../protos
outdir=./genproto

rm -rf $outdir
mkdir -p $outdir

protoc --proto_path=$protodir \
  --go_out=./$outdir --go_opt=paths=source_relative \
  --go-grpc_out=./$outdir --go-grpc_opt=paths=source_relative \
  --go-grpc_opt=Mwarehousemanagement/warehousemanagement.proto=ds.exercise.com/03_Communication/grpc-client/genproto/warehousemanagement \
  --go_opt=Mwarehousemanagement/warehousemanagement.proto=ds.exercise.com/03_Communication/grpc-client/genproto/warehousemanagement \
  --go-grpc_opt=Mauth/auth.proto=ds.exercise.com/03_Communication/grpc-client/genproto/auth \
  --go_opt=Mauth/auth.proto=ds.exercise.com/03_Communication/grpc-client/genproto/auth \
  --go-grpc_opt=Mcommon/common.proto=ds.exercise.com/03_Communication/grpc-client/genproto/common \
  --go_opt=Mcommon/common.proto=ds.exercise.com/03_Communication/grpc-client/genproto/common \
  $protodir/warehousemanagement/warehousemanagement.proto \
  $protodir/common/common.proto \
  $protodir/auth/auth.proto
