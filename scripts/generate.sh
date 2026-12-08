#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
generate_service() {
  svc="$1"
  model="$2"
  mkdir -p "$svc/internal/pb/swagger"
  protoc -I api --go_out="$svc/internal/pb" --go_opt=paths=source_relative \
    --go-grpc_out="$svc/internal/pb" --go-grpc_opt=paths=source_relative \
    "api/${svc}_api/$svc.proto" "api/models/$model.proto"
  protoc -I api --grpc-gateway_out="$svc/internal/pb" --grpc-gateway_opt=paths=source_relative \
    "api/${svc}_api/$svc.proto"
  protoc -I api --openapiv2_out="$svc/internal/pb/swagger" "api/${svc}_api/$svc.proto"
}
if [ "${1:-all}" = menu ] || [ "${1:-all}" = all ]; then
  generate_service menu menu_model
fi
if [ "${1:-all}" = orders ] || [ "${1:-all}" = all ]; then
  generate_service orders order_model
  protoc -I api --go_out=orders/internal/pb --go_opt=paths=source_relative \
    --go-grpc_out=orders/internal/pb --go-grpc_opt=paths=source_relative \
    --go_opt=Mmenu_api/menu.proto=coffee/orders/internal/pb/menu_api \
    --go_opt=Mmodels/menu_model.proto=coffee/orders/internal/pb/models \
    --go-grpc_opt=Mmenu_api/menu.proto=coffee/orders/internal/pb/menu_api \
    --go-grpc_opt=Mmodels/menu_model.proto=coffee/orders/internal/pb/models \
    api/menu_api/menu.proto api/models/menu_model.proto
fi
