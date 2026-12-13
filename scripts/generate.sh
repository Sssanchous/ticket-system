#!/bin/sh
set -eu
cd "$(dirname "$0")/.."

set -- -I api
if [ -n "${PROTOC_INCLUDE:-}" ]; then
  set -- "$@" -I "$PROTOC_INCLUDE"
fi

protoc "$@" \
  --go_out=internal/pb --go_opt=paths=source_relative \
  --go-grpc_out=internal/pb --go-grpc_opt=paths=source_relative \
  --grpc-gateway_out=internal/pb --grpc-gateway_opt=paths=source_relative \
  --openapiv2_out=internal/pb/swagger --openapiv2_opt=json_names_for_fields=false \
  api/ticket_api/tickets.proto
