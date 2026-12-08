FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o ./api ./cmd/api \
    && go build -o ./worker ./cmd/worker \
    && go build -o ./admin ./cmd/admin \
    && go build -o ./migrate ./cmd/migrate \
    && go build -o ./accountant-mock ./cmd/accountant-mock
FROM alpine:3.20
WORKDIR /app
RUN apk add --no-cache ca-certificates
COPY --from=build /src /app
CMD ["./api"]
