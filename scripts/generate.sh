#!/bin/sh
set -eu
cd "$(dirname "$0")/.."

# версии плагинов закреплены в модуле заявок
plugins=$(mktemp -d)
trap 'rm -rf "$plugins"' EXIT
export GOWORK=off
go -C ticket build -o "$plugins/" tool
export PATH="$plugins:$PATH"

for service in ticket history notification; do
  out="$service/internal/pb"
  mkdir -p "$out"
  pb="$(go -C "$service" list -m)/internal/pb"
  imports="Mmodels/ticket_model.proto=$pb/models,Mticket_api/tickets.proto=$pb/ticket_api,Mhistory_api/history.proto=$pb/history_api,Mnotification_api/notification.proto=$pb/notification_api"

  set -- -I api
  if [ -n "${PROTOC_INCLUDE:-}" ]; then
    set -- "$@" -I "$PROTOC_INCLUDE"
  fi
  # сервису заявок нужны оба клиента и http шлюз
  if [ "$service" = ticket ]; then
    mkdir -p "$out/swagger"
    protoc "$@" --grpc-gateway_out="$out" --grpc-gateway_opt="paths=source_relative,$imports" \
      --openapiv2_out="$out/swagger" --openapiv2_opt="json_names_for_fields=false,$imports" api/ticket_api/tickets.proto
    set -- "$@" api/ticket_api/tickets.proto api/history_api/history.proto api/notification_api/notification.proto
  else
    set -- "$@" "api/${service}_api/$service.proto"
  fi
  protoc "$@" --go_out="$out" --go_opt="paths=source_relative,$imports" api/models/ticket_model.proto
  protoc "$@" --go-grpc_out="$out" --go-grpc_opt="paths=source_relative,$imports"
done
