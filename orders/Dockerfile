FROM golang:1.25.0-alpine AS build
RUN apk add --no-cache protobuf protobuf-dev
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.10 && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1 && \
    go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.27.3 && \
    go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@v2.27.3
RUN go install github.com/vektra/mockery/v3@v3.5.0
WORKDIR /src
COPY api ./api
COPY scripts/generate.sh ./scripts/generate.sh
COPY orders ./orders
RUN sh scripts/generate.sh orders
WORKDIR /src/orders
RUN go mod tidy && mockery --config .mockery.yaml && go test -cover ./internal/services/ordersService && CGO_ENABLED=0 go build -o /app ./cmd/app
FROM scratch AS generated
COPY --from=build /src/orders/internal/pb /orders/internal/pb
COPY --from=build /src/orders/internal/services/ordersService/mocks /orders/internal/services/ordersService/mocks
COPY --from=build /src/orders/go.mod /orders/go.mod
COPY --from=build /src/orders/go.sum /orders/go.sum

FROM alpine:3.22 AS runtime
WORKDIR /app
COPY --from=build /app /app/server
COPY --from=build /src/orders/internal/pb/swagger /app/internal/pb/swagger
COPY --from=build /src/orders/config.docker.yaml /app/config.yaml
RUN adduser -D app
USER app
ENTRYPOINT ["/app/server"]
