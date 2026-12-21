#!/bin/bash
set -e

cd "$(dirname "$0")/.." || exit
export PATH="$PATH:${GOBIN:-$HOME/go/bin}:$HOME/protoc/bin"

mkdir -p ./microservices/gateway/internal/pb/swagger

for name in darkstore order dispatch; do
  api="proto/v1/${name}_api/$name.proto"
  model="proto/v1/models/${name}_model.proto"

  protoc -I ./microservices/$name/api \
    --go_out=./microservices/$name --go_opt=module=$name \
    --go-grpc_out=./microservices/$name --go-grpc_opt=module=$name \
    "$model" "$api"

  opts="module=gateway,M$api=gateway/internal/pb/$name/${name}_api,M$model=gateway/internal/pb/$name/models"

  protoc -I ./microservices/$name/api \
    --go_out=./microservices/gateway --go_opt="$opts" \
    --go-grpc_out=./microservices/gateway --go-grpc_opt="$opts" \
    "$model" "$api"

  protoc -I ./microservices/$name/api \
    --grpc-gateway_out=./microservices/gateway \
    --grpc-gateway_opt="$opts" \
    "$api"

  protoc -I ./microservices/$name/api \
    --openapiv2_out=./microservices/gateway/internal/pb/swagger \
    "$model" "$api"
done

api="proto/v1/darkstore_api/darkstore.proto"
model="proto/v1/models/darkstore_model.proto"
opts="module=order,M$api=order/internal/pb/darkstore/darkstore_api,M$model=order/internal/pb/darkstore/models"

protoc -I ./microservices/darkstore/api \
  --go_out=./microservices/order --go_opt="$opts" \
  --go-grpc_out=./microservices/order --go-grpc_opt="$opts" \
  "$model" "$api"
